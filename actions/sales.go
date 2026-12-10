package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"uuid"

	"app/models"
	"app/services"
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
	ErrSaleCustomerName       = errors.New("sale customer name required")
)

type InsufficientSaleStockError struct {
	ProductName string
}

func (e InsufficientSaleStockError) Error() string {
	return "insufficient stock: " + e.ProductName
}

type SaleItemInput struct {
	ProductID uuid.UUID
	Quantity  numeric.Decimal
	Discount  int64
}

type SalePaymentInput struct {
	Method    models.PaymentMethod
	Amount    int64
	Received  *int64
	Reference *string
}

type SaleCustomerInput struct {
	Name              *string
	DocumentType      *models.DocumentType
	DocumentNumber    *string
	DV                *int
	Email             *string
	Address           *string
	Phone             *string
	MunicipalityCode  *string
	LegalOrganization *string
	Tribute           *string
}

type saleCustomer struct {
	Name              *string
	DocumentType      *models.DocumentType
	DocumentNumber    *string
	DV                *int
	Email             *string
	Address           *string
	Phone             *string
	MunicipalityCode  *string
	LegalOrganization *string
	Tribute           *string
}

type saleLine struct {
	Type         models.SaleItemType
	ProductID    *uuid.UUID
	SKU          *string
	Description  string
	Quantity     numeric.Decimal
	UnitPrice    int64
	UnitCost     *int64
	Discount     int64
	DiscountRate numeric.Decimal
	TaxType      models.TaxType
	TaxRate      int
	BaseTotal    int64
	TaxTotal     int64
	Total        int64
}

type salePaymentRow struct {
	Method    models.PaymentMethod
	Amount    int64
	Received  *int64
	Change    *int64
	Reference *string
}

// CreateSaleFromConsultation emite la venta de una consulta
// Las lineas salen de los productos usados y el stock no se vuelve a descontar
func CreateSaleFromConsultation(
	ctx context.Context,
	user *models.User,
	consultationID uuid.UUID,
	payments []SalePaymentInput,
	notes *string,
) (models.Sale, error) {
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

		taxResponsible := services.From(ctx).TaxResponsible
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

		customer := customerFromOwner(consultation.Pet.Owner)

		return createSale(
			ctx,
			&consultation.Pet.OwnerID,
			customer,
			user.ID,
			&consultation.ID,
			lines,
			payments,
			notes,
		)
	})
}

// CreateSaleDirect emite una venta de mostrador a un cliente registrado u ocasional
func CreateSaleDirect(
	ctx context.Context,
	user *models.User,
	ownerID *uuid.UUID,
	customerInput SaleCustomerInput,
	items []SaleItemInput,
	payments []SalePaymentInput,
	notes *string,
) (models.Sale, error) {
	if len(items) == 0 {
		return models.Sale{}, ErrSaleNoItems
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Sale, error) {
		var customer saleCustomer
		if ownerID != nil {
			owner, err := model.Query[models.ThirdParty]().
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
			customer = customerFromOwner(&owner)
		} else {
			customer = customerFromInput(customerInput)
			if customer.Name == nil || *customer.Name == "" {
				return models.Sale{}, ErrSaleCustomerName
			}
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

		taxResponsible := services.From(ctx).TaxResponsible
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

		sale, err := createSale(ctx, ownerID, customer, user.ID, nil, lines, payments, notes)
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
	ownerID *uuid.UUID,
	customer saleCustomer,
	issuedByUserID uuid.UUID,
	consultationID *uuid.UUID,
	lines []saleLine,
	payments []SalePaymentInput,
	notes *string,
) (models.Sale, error) {
	var subtotal, discountTotal, taxTotal, total int64
	for _, line := range lines {
		subtotal += line.BaseTotal
		discountTotal += line.Discount
		taxTotal += line.TaxTotal
		total += line.Total
	}

	paymentRows, paymentType, err := buildSalePayments(payments, total)
	if err != nil {
		return models.Sale{}, err
	}

	counter, err := model.Query[models.SaleCounter]().
		WhereEq("id", 1).
		LockForUpdate().
		First(ctx)
	if err != nil {
		return models.Sale{}, err
	}

	next := counter.LastNumber + 1
	if err := model.Update(ctx, &counter, db.Values{"last_number": next}); err != nil {
		return models.Sale{}, err
	}

	consecutive := sales.Consecutive(next)
	referenceCode := consecutive

	sale := models.Sale{
		ConsecutiveNumber:         consecutive,
		ConsultationID:            consultationID,
		OwnerID:                   ownerID,
		CustomerName:              customer.Name,
		CustomerDocumentType:      customer.DocumentType,
		CustomerDocumentNumber:    customer.DocumentNumber,
		CustomerDV:                customer.DV,
		CustomerEmail:             customer.Email,
		CustomerAddress:           customer.Address,
		CustomerPhone:             customer.Phone,
		CustomerMunicipalityCode:  customer.MunicipalityCode,
		CustomerLegalOrganization: customer.LegalOrganization,
		CustomerTribute:           customer.Tribute,
		IssuedByUserID:            issuedByUserID,
		Status:                    models.SalePagado,
		PaymentType:               paymentType,
		Subtotal:                  subtotal,
		DiscountTotal:             discountTotal,
		TaxTotal:                  taxTotal,
		Total:                     total,
		ElectronicStatus:          models.ElectronicNoEnviada,
		ReferenceCode:             &referenceCode,
		ElectronicAttempts:        0,
		Notes:                     notes,
	}
	if err := model.Create(ctx, &sale); err != nil {
		return models.Sale{}, err
	}

	for _, line := range lines {
		item := models.SaleItem{
			SaleID:       sale.ID,
			Type:         line.Type,
			ProductID:    line.ProductID,
			SKU:          line.SKU,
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

func buildSalePayments(payments []SalePaymentInput, total int64) ([]salePaymentRow, models.SalePaymentType, error) {
	if len(payments) == 0 {
		return nil, "", ErrSaleNoPayments
	}

	var sum int64
	rows := make([]salePaymentRow, 0, len(payments))
	for _, payment := range payments {
		if payment.Amount <= 0 {
			return nil, "", ErrSalePaymentAmount
		}

		row := salePaymentRow{
			Method: payment.Method,
			Amount: payment.Amount,
		}

		switch payment.Method {
		case models.PaymentEfectivo:
			if payment.Received == nil || *payment.Received < payment.Amount {
				return nil, "", ErrSaleCashReceived
			}
			change := *payment.Received - payment.Amount
			row.Received = payment.Received
			row.Change = &change
		case models.PaymentTransferencia:
			if payment.Reference == nil || *payment.Reference == "" {
				return nil, "", ErrSaleTransferReference
			}
			row.Reference = payment.Reference
		default:
			row.Reference = payment.Reference
		}

		sum += payment.Amount
		rows = append(rows, row)
	}

	if sum != total {
		return nil, "", ErrSalePaymentsTotal
	}

	paymentType := models.SalePaymentMixto
	if len(payments) == 1 {
		switch payments[0].Method {
		case models.PaymentEfectivo:
			paymentType = models.SalePaymentEfectivo
		case models.PaymentTransferencia:
			paymentType = models.SalePaymentTransferencia
		case models.PaymentTarjeta:
			paymentType = models.SalePaymentTarjeta
		case models.PaymentNequi:
			paymentType = models.SalePaymentNequi
		case models.PaymentDaviplata:
			paymentType = models.SalePaymentDaviplata
		default:
			paymentType = models.SalePaymentOtro
		}
	}

	return rows, paymentType, nil
}

func buildSaleLine(
	product models.Product,
	quantity numeric.Decimal,
	unitPrice int64,
	discount int64,
	taxResponsible bool,
) (saleLine, error) {
	gross := int64(math.Round(quantity.Float64() * float64(unitPrice)))
	if discount < 0 || discount > gross {
		return saleLine{}, ErrSaleDiscount
	}

	totals := sales.Line(quantity, unitPrice, discount, product.TaxType, product.TaxRate, taxResponsible)
	productID := product.ID
	sku := product.SKU

	return saleLine{
		Type:         models.SaleItemType(product.Kind),
		ProductID:    &productID,
		SKU:          &sku,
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

func customerFromOwner(owner *models.ThirdParty) saleCustomer {
	name := owner.Name
	documentNumber := owner.DocumentNumber
	documentType := owner.DocumentType
	phone := owner.Cellphone
	address := owner.Street

	var municipalityCode *string
	if owner.Municipality != nil {
		code := owner.Municipality.Code
		municipalityCode = &code
	}

	return saleCustomer{
		Name:              &name,
		DocumentType:      &documentType,
		DocumentNumber:    &documentNumber,
		DV:                owner.DV,
		Email:             owner.Email,
		Address:           &address,
		Phone:             &phone,
		MunicipalityCode:  municipalityCode,
		LegalOrganization: owner.OrganizationType,
		Tribute:           owner.Tribute,
	}
}

func customerFromInput(input SaleCustomerInput) saleCustomer {
	return saleCustomer{
		Name:              input.Name,
		DocumentType:      input.DocumentType,
		DocumentNumber:    input.DocumentNumber,
		DV:                input.DV,
		Email:             input.Email,
		Address:           input.Address,
		Phone:             input.Phone,
		MunicipalityCode:  input.MunicipalityCode,
		LegalOrganization: input.LegalOrganization,
		Tribute:           input.Tribute,
	}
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
		if item.ProductID == nil {
			continue
		}
		quantities[*item.ProductID] = quantities[*item.ProductID].Add(item.Quantity)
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
