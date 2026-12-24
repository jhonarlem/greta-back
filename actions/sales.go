package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/sales"
)

var (
	ErrSaleConsultationExists = errors.New("sale consultation exists")
	ErrSaleNotOwnConsultation = errors.New("sale not own consultation")
	ErrSaleVoided             = errors.New("sale voided")
	ErrSaleNoItems            = errors.New("sale no items")
	ErrSaleNoPayments         = errors.New("sale no payments")
	ErrSalePaymentAmount      = errors.New("sale payment amount")
	ErrSalePaymentsTotal      = errors.New("sale payments total")
	ErrSaleCashReceived       = errors.New("sale cash received")
	ErrSaleTransferReference  = errors.New("sale transfer reference")
	ErrSaleProductInactive    = errors.New("sale product inactive")
	ErrSaleProductNoPrice     = errors.New("sale product no price")
	ErrSaleOwner              = errors.New("sale owner not active")
	ErrSaleDiscount           = errors.New("sale discount invalid")
	ErrSaleElectronicDisabled = errors.New("sale electronic invoicing disabled")
)

// consumidorFinalDocument es el documento del tercero CONSUMIDOR FINAL del seeder
const consumidorFinalDocument = "222222222222"

type InsufficientSaleStockError struct {
	ProductName string
}

func (e InsufficientSaleStockError) Error() string {
	return "insufficient stock: " + e.ProductName
}

type SaleItemInput struct {
	ProductID uuid.UUID
	Quantity  numeric.Decimal
	Discount  float64
}

type SalePaymentInput struct {
	Method    models.PaymentMethod
	Amount    float64
	Received  *float64
	Reference *string
}

// SaleInput trae el modo de la venta y sus datos opcionales
// IsElectronic decide si la venta sale al POS interno o se factura electronicamente
type SaleInput struct {
	IsElectronic bool
	DueDate      *date.Date
	Payments     []SalePaymentInput
	Notes        *string
}

type saleLine struct {
	ProductID    uuid.UUID
	Description  string
	Quantity     numeric.Decimal
	UnitPrice    float64
	UnitCost     *float64
	Discount     float64
	DiscountRate numeric.Decimal
	TaxType      models.TaxType
	TaxRate      int
	BaseTotal    float64
	TaxTotal     float64
	Total        float64
}

type salePaymentRow struct {
	Method    models.PaymentMethod
	Amount    float64
	Received  *float64
	Change    *float64
	Reference *string
}

// nextSaleNumber pide el consecutivo a la secuencia nativa correspondiente
// El POS y las facturas electronicas llevan secuencias separadas
func nextSaleNumber(ctx context.Context, isElectronic bool) (int, error) {
	sequence := "pos_sale_consecutive_seq"
	if isElectronic {
		sequence = "electronic_sale_consecutive_seq"
	}

	next, err := db.SelectOne[int64](ctx, "select nextval('"+sequence+"')")
	if err != nil {
		return 0, err
	}

	return int(next), nil
}

// nextSaleReturnNumber pide el siguiente consecutivo de devoluciones a la secuencia
func nextSaleReturnNumber(ctx context.Context) (int, error) {
	next, err := db.SelectOne[int64](ctx, "select nextval('sale_return_consecutive_seq')")
	if err != nil {
		return 0, err
	}

	return int(next), nil
}

// consumidorFinalID resuelve el tercero CONSUMIDOR FINAL para ventas sin cliente
func consumidorFinalID(ctx context.Context) (uuid.UUID, error) {
	party, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", consumidorFinalDocument).
		First(ctx)
	if err != nil {
		return uuid.Nil(), ErrSaleOwner
	}

	return party.ID, nil
}

// CreateSaleFromConsultation emite la venta de una consulta
// Las lineas salen de los productos usados y el stock no se vuelve a descontar
func CreateSaleFromConsultation(
	ctx context.Context,
	user *models.User,
	consultationID uuid.UUID,
	input SaleInput,
) (models.Sale, error) {
	if len(input.Payments) == 0 {
		return models.Sale{}, ErrSaleNoPayments
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Sale, error) {
		consultation, err := model.Query[models.Consultation]().
			With("pet", "pet.owner", "pet.owner.municipality", "veterinarian", "products", "products.product").
			WhereEq("id", consultationID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.Sale{}, err
		}

		if user.IsVeterinario() {
			own, err := VeterinarianForUser(ctx, user)
			if err != nil {
				return models.Sale{}, err
			}
			if own == nil || own.ID != consultation.VeterinarianID {
				return models.Sale{}, ErrSaleNotOwnConsultation
			}
		}
		if !user.IsAdmin() && !user.IsVeterinario() {
			return models.Sale{}, ErrSaleNotOwnConsultation
		}

		exists, err := model.Query[models.Sale]().
			WhereEq("consultation_id", consultation.ID).
			Exists(ctx)
		if err != nil {
			return models.Sale{}, err
		}
		if exists {
			return models.Sale{}, ErrSaleConsultationExists
		}

		if consultation.Pet == nil || consultation.Pet.Owner == nil {
			return models.Sale{}, fmt.Errorf("la consulta no tiene mascota o propietario")
		}
		if !consultation.Pet.Owner.IsActive {
			return models.Sale{}, ErrSaleOwner
		}

		settings, err := ClinicSettingsFor(ctx)
		if err != nil {
			return models.Sale{}, err
		}

		taxResponsible := settings.IsVatResponsible
		lines := make([]saleLine, 0, len(consultation.Products))
		for _, item := range consultation.Products {
			if item.Product == nil {
				return models.Sale{}, fmt.Errorf("la linea de la consulta no tiene producto")
			}

			line, err := buildSaleLine(
				*item.Product,
				item.Quantity,
				item.UnitPrice,
				0,
				taxResponsible,
			)
			if err != nil {
				return models.Sale{}, err
			}
			lines = append(lines, line)
		}

		return createSale(
			ctx,
			consultation.Pet.Owner,
			user.ID,
			&consultation.ID,
			lines,
			settings,
			input,
		)
	})
}

// CreateSaleDirect emite una venta de mostrador
// Sin owner_id la venta queda al CONSUMIDOR FINAL para no frenar el mostrador
func CreateSaleDirect(
	ctx context.Context,
	user *models.User,
	ownerID *uuid.UUID,
	items []SaleItemInput,
	input SaleInput,
) (models.Sale, error) {
	if len(items) == 0 {
		return models.Sale{}, ErrSaleNoItems
	}
	if len(input.Payments) == 0 {
		return models.Sale{}, ErrSaleNoPayments
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Sale, error) {
		var owner models.ThirdParty
		if ownerID != nil {
			found, err := model.Query[models.ThirdParty]().
				With("municipality").
				WhereEq("id", *ownerID).
				WhereEq("is_owner", true).
				WhereEq("is_active", true).
				First(ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return models.Sale{}, ErrSaleOwner
				}
				return models.Sale{}, err
			}
			owner = found
		} else {
			found, err := model.Query[models.ThirdParty]().
				With("municipality").
				WhereEq("document_number", consumidorFinalDocument).
				First(ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return models.Sale{}, ErrSaleOwner
				}
				return models.Sale{}, err
			}
			owner = found
		}
		if !owner.IsActive {
			return models.Sale{}, ErrSaleOwner
		}

		grouped, ids := groupSaleItems(items)
		rows, err := model.Query[models.Product]().
			WhereIn("id", ids).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return models.Sale{}, err
		}

		byID := make(map[uuid.UUID]models.Product, len(rows))
		for _, product := range rows {
			byID[product.ID] = product
		}

		settings, err := ClinicSettingsFor(ctx)
		if err != nil {
			return models.Sale{}, err
		}

		taxResponsible := settings.IsVatResponsible
		lines := make([]saleLine, 0, len(items))
		for _, item := range items {
			product, ok := byID[item.ProductID]
			if !ok || !product.IsActive {
				return models.Sale{}, ErrSaleProductInactive
			}
			if product.SalePrice == nil {
				return models.Sale{}, ErrSaleProductNoPrice
			}

			line, err := buildSaleLine(product, item.Quantity, *product.SalePrice, item.Discount, taxResponsible)
			if err != nil {
				return models.Sale{}, err
			}
			lines = append(lines, line)
		}

		for _, productID := range ids {
			product := byID[productID]
			if product.TrackStock && product.CurrentStock.Cmp(grouped[productID]) < 0 {
				return models.Sale{}, InsufficientSaleStockError{ProductName: product.Name}
			}
		}

		sale, err := createSale(ctx, &owner, user.ID, nil, lines, settings, input)
		if err != nil {
			return models.Sale{}, err
		}

		for _, productID := range ids {
			product := byID[productID]
			if !product.TrackStock {
				continue
			}

			newStock := product.CurrentStock.Sub(grouped[productID])
			if err := model.Update(ctx, &product, db.Values{"current_stock": newStock}); err != nil {
				return models.Sale{}, err
			}
		}

		return sale, nil
	})
}

// VoidSale anula una venta y devuelve el stock solo cuando es venta directa
func VoidSale(ctx context.Context, user *models.User, saleID uuid.UUID, reason string) (models.Sale, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Sale, error) {
		sale, err := model.Query[models.Sale]().
			With("items").
			WhereEq("id", saleID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.Sale{}, err
		}
		if sale.Status == models.SaleAnulado {
			return models.Sale{}, ErrSaleVoided
		}

		hasReturns, err := model.Query[models.SaleReturn]().
			WhereEq("sale_id", sale.ID).
			Exists(ctx)
		if err != nil {
			return models.Sale{}, err
		}
		if hasReturns {
			return models.Sale{}, ErrSaleReturnsExist
		}

		if sale.ConsultationID == nil {
			if err := restoreSaleStock(ctx, sale.Items); err != nil {
				return models.Sale{}, err
			}
		}

		now := date.Now(ctx)
		voidedBy := user.ID
		if err := model.Update(ctx, &sale, db.Values{
			"status":            models.SaleAnulado,
			"voided_by_user_id": voidedBy,
			"void_reason":       reason,
			"voided_at":         now,
		}); err != nil {
			return models.Sale{}, err
		}

		sale.Status = models.SaleAnulado
		sale.VoidedByUserID = &voidedBy
		sale.VoidReason = &reason
		sale.VoidedAt = &now

		return sale, nil
	})
}

func createSale(
	ctx context.Context,
	owner *models.ThirdParty,
	issuedByUserID uuid.UUID,
	consultationID *uuid.UUID,
	lines []saleLine,
	settings models.ClinicSetting,
	input SaleInput,
) (models.Sale, error) {
	var subtotal, discountTotal, taxTotal, total float64
	for _, line := range lines {
		subtotal += line.BaseTotal
		discountTotal += line.Discount
		taxTotal += line.TaxTotal
		total += line.Total
	}
	subtotal = money.Round(subtotal)
	discountTotal = money.Round(discountTotal)
	taxTotal = money.Round(taxTotal)
	total = money.Round(total)

	paymentRows, err := buildSalePayments(input.Payments, total)
	if err != nil {
		return models.Sale{}, err
	}

	if input.IsElectronic && !settings.IsElectronicInvoicingEnabled {
		return models.Sale{}, ErrSaleElectronicDisabled
	}

	next, err := nextSaleNumber(ctx, input.IsElectronic)
	if err != nil {
		return models.Sale{}, err
	}
	consecutive := sales.Consecutive(input.IsElectronic, next)

	ownerID := owner.ID
	sale := models.Sale{
		ConsecutiveNumber: consecutive,
		ConsultationID:    consultationID,
		OwnerID:           ownerID,
		IssuedByUserID:    issuedByUserID,
		IsElectronic:      input.IsElectronic,
		ElectronicStatus:  electronicStatusFor(input.IsElectronic),
		DueDate:           input.DueDate,
		Status:            models.SalePagado,
		Subtotal:          subtotal,
		DiscountTotal:     discountTotal,
		TaxTotal:          taxTotal,
		Total:             total,
		CustomerSnapshot:  customerSnapshot(owner),
		Notes:             input.Notes,
	}
	if input.IsElectronic {
		reference := consecutive
		sale.ReferenceCode = &reference
	}

	if err := model.Create(ctx, &sale); err != nil {
		return models.Sale{}, err
	}

	for _, line := range lines {
		item := models.SaleItem{
			SaleID:       sale.ID,
			ProductID:    line.ProductID,
			Description:  line.Description,
			Quantity:     line.Quantity,
			UnitPrice:    line.UnitPrice,
			UnitCost:     line.UnitCost,
			Discount:     line.Discount,
			DiscountRate: line.DiscountRate,
			TaxType:      line.TaxType,
			TaxRate:      line.TaxRate,
			BaseTotal:    line.BaseTotal,
			TaxTotal:     line.TaxTotal,
			Total:        line.Total,
		}
		if err := model.Create(ctx, &item); err != nil {
			return models.Sale{}, err
		}
	}

	for _, payment := range paymentRows {
		row := models.SalePayment{
			SaleID:    sale.ID,
			Method:    payment.Method,
			Amount:    payment.Amount,
			Received:  payment.Received,
			Change:    payment.Change,
			Reference: payment.Reference,
		}
		if err := model.Create(ctx, &row); err != nil {
			return models.Sale{}, err
		}
	}

	return sale, nil
}

// electronicStatusFor marca las ventas del POS como no_aplica
func electronicStatusFor(isElectronic bool) models.ElectronicStatus {
	if isElectronic {
		return models.ElectronicNoEnviada
	}

	return models.ElectronicNoAplica
}

// customerSnapshot congela los datos del cliente al momento de la venta
// Sirve para reconstruir el customer de Factus v2 sin depender de cambios futuros
func customerSnapshot(owner *models.ThirdParty) *db.JSON[map[string]any] {
	if owner == nil {
		return nil
	}

	snapshot := map[string]any{
		"document_type":           string(owner.DocumentType),
		"document_number":         owner.DocumentNumber,
		"name":                    owner.Name,
		"email":                   owner.Email,
		"phone":                   owner.Cellphone,
		"address":                 owner.Street,
		"organization_type":       owner.OrganizationType,
		"tribute":                 owner.Tribute,
		"fiscal_responsibilities": owner.FiscalResponsibilities,
	}
	if owner.DV != nil {
		snapshot["dv"] = *owner.DV
	}
	if owner.Company != nil {
		snapshot["company"] = *owner.Company
	}
	if owner.Municipality != nil {
		snapshot["municipality_code"] = owner.Municipality.Code
	}

	value := db.NewJSON(snapshot)

	return &value
}

func buildSalePayments(payments []SalePaymentInput, total float64) ([]salePaymentRow, error) {
	var sum float64
	rows := make([]salePaymentRow, 0, len(payments))
	for _, payment := range payments {
		amount := money.Round(payment.Amount)
		if amount <= 0 {
			return nil, ErrSalePaymentAmount
		}

		row := salePaymentRow{
			Method: payment.Method,
			Amount: amount,
		}

		switch payment.Method {
		case models.PaymentEfectivo:
			if payment.Received == nil || *payment.Received < amount {
				return nil, ErrSaleCashReceived
			}
			received := money.Round(*payment.Received)
			change := money.Round(received - amount)
			row.Received = &received
			row.Change = &change
		case models.PaymentTransferencia:
			if payment.Reference == nil || *payment.Reference == "" {
				return nil, ErrSaleTransferReference
			}
			row.Reference = payment.Reference
		default:
			row.Reference = payment.Reference
		}

		sum += amount
		rows = append(rows, row)
	}

	if !money.Equal(sum, total) {
		return nil, ErrSalePaymentsTotal
	}

	return rows, nil
}

func buildSaleLine(
	product models.Product,
	quantity numeric.Decimal,
	unitPrice float64,
	discount float64,
	taxResponsible bool,
) (saleLine, error) {
	unitPrice = money.Round(unitPrice)
	discount = money.Round(discount)
	gross := money.Round(quantity.Float64() * unitPrice)
	if discount < 0 || discount > gross {
		return saleLine{}, ErrSaleDiscount
	}

	totals := sales.Line(quantity, unitPrice, discount, product.TaxType, product.TaxRate, taxResponsible)

	return saleLine{
		ProductID:    product.ID,
		Description:  product.Name,
		Quantity:     quantity,
		UnitPrice:    unitPrice,
		UnitCost:     product.PurchasePrice,
		Discount:     totals.Discount,
		DiscountRate: sales.DiscountRate(gross, totals.Discount),
		TaxType:      product.TaxType,
		TaxRate:      product.TaxRate,
		BaseTotal:    totals.Base,
		TaxTotal:     totals.Tax,
		Total:        totals.Total,
	}, nil
}

func groupSaleItems(items []SaleItemInput) (map[uuid.UUID]numeric.Decimal, []uuid.UUID) {
	grouped := make(map[uuid.UUID]numeric.Decimal, len(items))
	ids := make([]uuid.UUID, 0, len(items))

	for _, item := range items {
		if _, ok := grouped[item.ProductID]; ok {
			grouped[item.ProductID] = grouped[item.ProductID].Add(item.Quantity)
			continue
		}

		grouped[item.ProductID] = item.Quantity
		ids = append(ids, item.ProductID)
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].String() < ids[j].String()
	})

	return grouped, ids
}

func restoreSaleStock(ctx context.Context, items []models.SaleItem) error {
	quantities := make(map[uuid.UUID]numeric.Decimal)

	for _, item := range items {
		quantities[item.ProductID] = quantities[item.ProductID].Add(item.Quantity)
	}

	return restoreStockQuantities(ctx, quantities)
}

// restoreStockQuantities suma al inventario las cantidades indicadas
// Los productos se bloquean en orden de id para no cruzar transacciones
func restoreStockQuantities(ctx context.Context, quantities map[uuid.UUID]numeric.Decimal) error {
	ids := make([]uuid.UUID, 0, len(quantities))

	for id, quantity := range quantities {
		if quantity.Cmp(numeric.Decimal{}) <= 0 {
			continue
		}
		ids = append(ids, id)
	}

	if len(ids) == 0 {
		return nil
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].String() < ids[j].String()
	})

	products, err := model.Query[models.Product]().
		WhereIn("id", ids).
		OrderBy("id").
		LockForUpdate().
		Get(ctx)
	if err != nil {
		return err
	}

	for _, product := range products {
		if !product.TrackStock {
			continue
		}

		newStock := product.CurrentStock.Add(quantities[product.ID])
		if err := model.Update(ctx, &product, db.Values{"current_stock": newStock}); err != nil {
			return err
		}
	}

	return nil
}
