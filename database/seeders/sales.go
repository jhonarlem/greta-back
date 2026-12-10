package seeders

import (
	"context"
	"fmt"
	"math"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/services"
	salesupport "app/support/sales"
)

type seedSaleItem struct {
	SKU      string
	Quantity numeric.Decimal
	Discount int64
}

type seedSalePayment struct {
	Method    models.PaymentMethod
	Amount    int64
	Received  *int64
	Change    *int64
	Reference *string
}

type seedSale struct {
	Consecutive string
	PetName     string
	ConsultedAt *time.Time
	Customer    string
	Items       []seedSaleItem
	Payments    []seedSalePayment
	Status      models.SaleStatus
	VoidReason  string
}

type seedSaleLine struct {
	Type         models.SaleItemType
	ProductID    uuid.UUID
	SKU          string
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

type seedSaleCustomer struct {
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

// Sales deja diez ventas de ejemplo: tres de consulta y siete de mostrador
// Se puede correr varias veces porque busca por consecutivo y no repite stock
func sales(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "consultations"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return err
	}

	owner, err := model.Query[models.ThirdParty]().
		With("municipality").
		WhereEq("document_number", "1020304050").
		First(ctx)
	if err != nil {
		return err
	}

	consumidor, err := model.Query[models.ThirdParty]().
		With("municipality").
		WhereEq("document_number", "222222222222").
		First(ctx)
	if err != nil {
		return err
	}

	luna, err := model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", "LUNA").
		First(ctx)
	if err != nil {
		return err
	}
	michi, err := model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", "MICHI").
		First(ctx)
	if err != nil {
		return err
	}

	vetUser, err := model.Query[models.User]().
		WhereEq("email", "veterinario@greta.com").
		First(ctx)
	if err != nil {
		return err
	}
	adminUser, err := model.Query[models.User]().
		WhereEq("email", "admin@greta.com").
		First(ctx)
	if err != nil {
		return err
	}

	pets := map[string]models.Pet{
		"LUNA":  luna,
		"MICHI": michi,
	}

	directSKUs := []string{
		"ALIMENTO-ADULTO-15",
		"ARENA-GATO-10",
		"COLLAR-ANTIPULGAS",
		"JUGUETE-MORDEDOR",
		"CORREA-ARNES",
		"SHAMPOO-ANTIPULGAS",
		"ALCOHOL-500",
		"CONSULTA-GENERAL",
	}
	rows, err := model.Query[models.Product]().WhereIn("sku", directSKUs).Get(ctx)
	if err != nil {
		return err
	}
	productsBySKU := make(map[string]models.Product, len(rows))
	productsByID := make(map[uuid.UUID]models.Product, len(rows))
	for _, product := range rows {
		productsBySKU[product.SKU] = product
		productsByID[product.ID] = product
	}

	received30 := int64(50000)
	received120 := int64(150000)
	received20 := int64(25000)
	received50 := int64(50000)
	auth1 := "AUTH-0001"
	auth2 := "AUTH-0002"
	auth3 := "AUTH-0003"
	trf1 := "TRF-0001"
	trf2 := "TRF-0002"
	trf3 := "TRF-0003"
	trf4 := "TRF-0004"

	seed := []seedSale{
		{
			Consecutive: "FACT-0001",
			PetName:     "LUNA",
			ConsultedAt: preventiveConsultationTime(2026, 11, 5, 14, 30),
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 30000, Received: &received30},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0002",
			PetName:     "MICHI",
			ConsultedAt: preventiveConsultationTime(2026, 4, 18, 16, 0),
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 38000, Reference: &auth1},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0003",
			PetName:     "LUNA",
			ConsultedAt: preventiveConsultationTime(2026, 3, 10, 14, 0),
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 12000, Reference: &trf1},
			},
			Status:     models.SaleAnulado,
			VoidReason: "PRUEBA DE ANULACION",
		},
		{
			Consecutive: "FACT-0004",
			Customer:    "OWNER",
			Items: []seedSaleItem{
				{SKU: "ALIMENTO-ADULTO-15", Quantity: numeric.MustParse("1.00"), Discount: 5000},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 120000, Received: &received120},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0005",
			Customer:    "OWNER",
			Items: []seedSaleItem{
				{SKU: "ARENA-GATO-10", Quantity: numeric.MustParse("2.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 76000, Reference: &trf2},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0006",
			Customer:    "FINAL",
			Items: []seedSaleItem{
				{SKU: "COLLAR-ANTIPULGAS", Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 35000, Reference: &auth2},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0007",
			Customer:    "FINAL",
			Items: []seedSaleItem{
				{SKU: "JUGUETE-MORDEDOR", Quantity: numeric.MustParse("2.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 20000, Received: &received20},
				{Method: models.PaymentTransferencia, Amount: 24000, Reference: &trf3},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0008",
			Customer:    "OWNER",
			Items: []seedSaleItem{
				{SKU: "CORREA-ARNES", Quantity: numeric.MustParse("1.00"), Discount: 5000},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 50000, Received: &received50},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0009",
			Customer:    "FINAL",
			Items: []seedSaleItem{
				{SKU: "SHAMPOO-ANTIPULGAS", Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 28000, Reference: &trf4},
			},
			Status: models.SalePagado,
		},
		{
			Consecutive: "FACT-0010",
			Customer:    "OWNER",
			Items: []seedSaleItem{
				{SKU: "CONSULTA-GENERAL", Quantity: numeric.MustParse("1.00")},
				{SKU: "ALCOHOL-500", Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 59000, Reference: &auth3},
			},
			Status: models.SalePagado,
		},
	}

	taxResponsible := services.From(ctx).TaxResponsible
	voidedAt := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, item := range seed {
			exists, err := model.Query[models.Sale]().
				WhereEq("consecutive_number", item.Consecutive).
				Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}

			var lines []seedSaleLine
			var ownerID *uuid.UUID
			var customer seedSaleCustomer
			var consultationID *uuid.UUID
			grouped := make(map[uuid.UUID]numeric.Decimal)

			if item.ConsultedAt != nil {
				pet := pets[item.PetName]
				consultation, err := model.Query[models.Consultation]().
					With("pet", "pet.owner", "pet.owner.municipality", "products", "products.product").
					WhereEq("pet_id", pet.ID).
					WhereEq("consulted_at", *item.ConsultedAt).
					First(ctx)
				if err != nil {
					return err
				}
				if consultation.Pet == nil || consultation.Pet.Owner == nil {
					return fmt.Errorf("la consulta %s no tiene propietario", item.Consecutive)
				}

				ownerID = &consultation.Pet.OwnerID
				customer = saleCustomerFromParty(*consultation.Pet.Owner)
				consultationID = &consultation.ID

				for _, line := range consultation.Products {
					if line.Product == nil {
						return fmt.Errorf("la consulta %s tiene una linea sin producto", item.Consecutive)
					}
					saleLine, err := buildSeedSaleLine(*line.Product, line.Quantity, line.UnitPrice, 0, taxResponsible)
					if err != nil {
						return err
					}
					lines = append(lines, saleLine)
				}
			} else {
				party := owner
				if item.Customer == "FINAL" {
					party = consumidor
				}
				ownerID = &party.ID
				customer = saleCustomerFromParty(party)

				for _, saleItem := range item.Items {
					product, ok := productsBySKU[saleItem.SKU]
					if !ok {
						return fmt.Errorf("no existe el producto %s para el seeder de ventas", saleItem.SKU)
					}
					if product.SalePrice == nil {
						return fmt.Errorf("el producto %s no tiene precio de venta", saleItem.SKU)
					}

					line, err := buildSeedSaleLine(product, saleItem.Quantity, *product.SalePrice, saleItem.Discount, taxResponsible)
					if err != nil {
						return err
					}
					lines = append(lines, line)

					if _, ok := grouped[product.ID]; !ok {
						grouped[product.ID] = numeric.Decimal{}
					}
					grouped[product.ID] = grouped[product.ID].Add(saleItem.Quantity)
				}

				for productID, quantity := range grouped {
					product := productsByID[productID]
					if product.TrackStock && product.CurrentStock.Cmp(quantity) < 0 {
						return fmt.Errorf("no hay stock suficiente del producto %s para el seeder de ventas", product.SKU)
					}
				}
			}

			var subtotal, discountTotal, taxTotal, total int64
			for _, line := range lines {
				subtotal += line.BaseTotal
				discountTotal += line.Discount
				taxTotal += line.TaxTotal
				total += line.Total
			}

			payments, paymentType, err := buildSeedSalePayments(item.Payments, total)
			if err != nil {
				return fmt.Errorf("venta %s: %w", item.Consecutive, err)
			}

			counter, err := model.Query[models.SaleCounter]().
				WhereEq("id", 1).
				LockForUpdate().
				First(ctx)
			if err != nil {
				return err
			}
			next := counter.LastNumber + 1
			if err := model.Update(ctx, &counter, db.Values{"last_number": next}); err != nil {
				return err
			}

			referenceCode := item.Consecutive

			sale := models.Sale{
				ConsecutiveNumber:         item.Consecutive,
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
				IssuedByUserID:            vetUser.ID,
				Status:                    item.Status,
				PaymentType:               paymentType,
				Subtotal:                  subtotal,
				DiscountTotal:             discountTotal,
				TaxTotal:                  taxTotal,
				Total:                     total,
				ElectronicStatus:          models.ElectronicNoEnviada,
				ReferenceCode:             &referenceCode,
				ElectronicAttempts:        0,
			}
			if item.Status == models.SaleAnulado {
				sale.VoidedByUserID = &adminUser.ID
				sale.VoidReason = &item.VoidReason
				sale.VoidedAt = &voidedAt
			}

			if err := model.Create(ctx, &sale); err != nil {
				return err
			}

			for _, line := range lines {
				productID := line.ProductID
				sku := line.SKU
				if err := model.Create(ctx, &models.SaleItem{
					SaleID:       sale.ID,
					Type:         line.Type,
					ProductID:    &productID,
					SKU:          &sku,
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
				}); err != nil {
					return err
				}
			}

			for _, payment := range payments {
				if err := model.Create(ctx, &models.SalePayment{
					SaleID:    sale.ID,
					Method:    payment.Method,
					Amount:    payment.Amount,
					Received:  payment.Received,
					Change:    payment.Change,
					Reference: payment.Reference,
				}); err != nil {
					return err
				}
			}

			for productID, quantity := range grouped {
				product := productsByID[productID]
				if !product.TrackStock {
					continue
				}
				newStock := product.CurrentStock.Sub(quantity)
				if err := model.Update(ctx, &product, db.Values{"current_stock": newStock}); err != nil {
					return err
				}
				product.CurrentStock = newStock
				productsByID[productID] = product
				productsBySKU[product.SKU] = product
			}
		}

		counter, err := model.Query[models.SaleCounter]().
			WhereEq("id", 1).
			First(ctx)
		if err != nil {
			return err
		}
		if counter.LastNumber < len(seed) {
			if err := model.Update(ctx, &counter, db.Values{"last_number": len(seed)}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func saleCustomerFromParty(party models.ThirdParty) seedSaleCustomer {
	name := party.Name
	documentType := party.DocumentType
	documentNumber := party.DocumentNumber
	phone := party.Cellphone
	address := party.Street

	var municipalityCode *string
	if party.Municipality != nil {
		code := party.Municipality.Code
		municipalityCode = &code
	}

	return seedSaleCustomer{
		Name:              &name,
		DocumentType:      &documentType,
		DocumentNumber:    &documentNumber,
		DV:                party.DV,
		Email:             party.Email,
		Address:           &address,
		Phone:             &phone,
		MunicipalityCode:  municipalityCode,
		LegalOrganization: party.OrganizationType,
		Tribute:           party.Tribute,
	}
}

func buildSeedSaleLine(
	product models.Product,
	quantity numeric.Decimal,
	unitPrice int64,
	discount int64,
	taxResponsible bool,
) (seedSaleLine, error) {
	gross := int64(math.Round(quantity.Float64() * float64(unitPrice)))
	if discount < 0 || discount > gross {
		return seedSaleLine{}, fmt.Errorf("descuento invalido para el producto %s", product.SKU)
	}

	totals := salesupport.Line(quantity, unitPrice, discount, product.TaxType, product.TaxRate, taxResponsible)

	return seedSaleLine{
		Type:         models.SaleItemType(product.Kind),
		ProductID:    product.ID,
		SKU:          product.SKU,
		Description:  product.Name,
		Quantity:     quantity,
		UnitPrice:    unitPrice,
		UnitCost:     product.PurchasePrice,
		Discount:     totals.Discount,
		DiscountRate: salesupport.DiscountRate(gross, totals.Discount),
		TaxType:      product.TaxType,
		TaxRate:      product.TaxRate,
		BaseTotal:    totals.Base,
		TaxTotal:     totals.Tax,
		Total:        totals.Total,
	}, nil
}

func buildSeedSalePayments(
	seed []seedSalePayment,
	total int64,
) ([]seedSalePayment, models.SalePaymentType, error) {
	if len(seed) == 0 {
		return nil, "", fmt.Errorf("la venta no tiene pagos")
	}

	var sum int64
	rows := make([]seedSalePayment, 0, len(seed))
	for _, payment := range seed {
		if payment.Amount <= 0 {
			return nil, "", fmt.Errorf("el monto del pago debe ser mayor que cero")
		}

		row := payment
		switch payment.Method {
		case models.PaymentEfectivo:
			if payment.Received == nil || *payment.Received < payment.Amount {
				return nil, "", fmt.Errorf("el efectivo recibido no cubre el pago")
			}
			change := *payment.Received - payment.Amount
			row.Change = &change
		case models.PaymentTransferencia:
			if payment.Reference == nil || *payment.Reference == "" {
				return nil, "", fmt.Errorf("la transferencia necesita serial")
			}
		}

		sum += payment.Amount
		rows = append(rows, row)
	}

	if sum != total {
		return nil, "", fmt.Errorf("los pagos suman %d y el total es %d", sum, total)
	}

	paymentType := models.SalePaymentMixto
	if len(seed) == 1 {
		switch seed[0].Method {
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
