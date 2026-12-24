package seeders

import (
	"context"
	"fmt"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	salesupport "app/support/sales"
)

type seedSaleItem struct {
	SKU      string
	Quantity numeric.Decimal
	Discount float64
}

type seedSalePayment struct {
	Method    models.PaymentMethod
	Amount    float64
	Received  *float64
	Change    *float64
	Reference *string
}

type seedSale struct {
	PetName      string
	ConsultedAt  *time.Time
	Customer     string
	IsElectronic bool
	Items        []seedSaleItem
	Payments     []seedSalePayment
	Status       models.SaleStatus
	VoidReason   string
}

type seedSaleLine struct {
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

// sales deja diez ventas de ejemplo: tres de consulta y siete de mostrador
// Una de las de mostrador es electronica para probar el modo hibrido de Factus
// Se puede correr varias veces porque se salta si ya hay ventas sembradas
func sales(ctx context.Context) error {
	exists, err := model.Query[models.Sale]().Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	if err := laravel.CallSeeder(ctx, "consultations"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "settings"); err != nil {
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

	settings, err := model.Query[models.ClinicSetting]().First(ctx)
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

	received30 := 50000.0
	received120 := 150000.0
	received20 := 25000.0
	received50 := 50000.0
	auth1 := "AUTH-0001"
	auth2 := "AUTH-0002"
	auth3 := "AUTH-0003"
	trf1 := "TRF-0001"
	trf2 := "TRF-0002"
	trf3 := "TRF-0003"
	trf4 := "TRF-0004"

	seed := []seedSale{
		{
			PetName:     "LUNA",
			ConsultedAt: preventiveConsultationTime(2026, 11, 5, 14, 30),
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 30000, Received: &received30},
			},
			Status: models.SalePagado,
		},
		{
			PetName:     "MICHI",
			ConsultedAt: preventiveConsultationTime(2026, 4, 18, 16, 0),
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 38000, Reference: &auth1},
			},
			Status: models.SalePagado,
		},
		{
			PetName:     "LUNA",
			ConsultedAt: preventiveConsultationTime(2026, 3, 10, 14, 0),
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 12000, Reference: &trf1},
			},
			Status:     models.SaleAnulado,
			VoidReason: "PRUEBA DE ANULACION",
		},
		{
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: "ALIMENTO-ADULTO-15", Quantity: numeric.MustParse("1.00"), Discount: 5000},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 120000, Received: &received120},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: "ARENA-GATO-10", Quantity: numeric.MustParse("2.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 76000, Reference: &trf2},
			},
			Status: models.SalePagado,
		},
		{
			Customer:     "FINAL",
			IsElectronic: true,
			Items: []seedSaleItem{
				{SKU: "COLLAR-ANTIPULGAS", Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 35000, Reference: &auth2},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "FINAL",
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
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: "CORREA-ARNES", Quantity: numeric.MustParse("1.00"), Discount: 5000},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 50000, Received: &received50},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "FINAL",
			Items: []seedSaleItem{
				{SKU: "SHAMPOO-ANTIPULGAS", Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 28000, Reference: &trf4},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "OWNER",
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

	taxResponsible := settings.IsVatResponsible
	voidedAt := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, item := range seed {
			var lines []seedSaleLine
			var party models.ThirdParty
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
					return fmt.Errorf("la venta de consulta no tiene propietario")
				}

				party = *consultation.Pet.Owner
				consultationID = &consultation.ID

				for _, line := range consultation.Products {
					if line.Product == nil {
						return fmt.Errorf("la linea de la consulta no tiene producto")
					}
					saleLine, err := buildSeedSaleLine(*line.Product, line.Quantity, line.UnitPrice, 0, taxResponsible)
					if err != nil {
						return err
					}
					lines = append(lines, saleLine)
				}
			} else {
				party = owner
				if item.Customer == "FINAL" {
					party = consumidor
				}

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

					grouped[product.ID] = grouped[product.ID].Add(saleItem.Quantity)
				}

				for productID, quantity := range grouped {
					product := productsByID[productID]
					if product.TrackStock && product.CurrentStock.Cmp(quantity) < 0 {
						return fmt.Errorf("no hay stock suficiente del producto %s para el seeder de ventas", product.SKU)
					}
				}
			}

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

			payments, err := buildSeedSalePayments(item.Payments, total)
			if err != nil {
				return fmt.Errorf("venta de ejemplo: %w", err)
			}

			next, err := nextSeedSaleNumber(ctx, item.IsElectronic)
			if err != nil {
				return err
			}
			consecutive := salesupport.Consecutive(item.IsElectronic, next)

			sale := models.Sale{
				ConsecutiveNumber: consecutive,
				ConsultationID:    consultationID,
				OwnerID:           party.ID,
				IssuedByUserID:    vetUser.ID,
				IsElectronic:      item.IsElectronic,
				ElectronicStatus:  seedElectronicStatus(item.IsElectronic),
				Status:            item.Status,
				Subtotal:          subtotal,
				DiscountTotal:     discountTotal,
				TaxTotal:          taxTotal,
				Total:             total,
				CustomerSnapshot:  seedCustomerSnapshot(party),
			}
			if item.IsElectronic {
				reference := consecutive
				sale.ReferenceCode = &reference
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
				if err := model.Create(ctx, &models.SaleItem{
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

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

// nextSeedSaleNumber pide el consecutivo a la secuencia del modo de la venta
func nextSeedSaleNumber(ctx context.Context, isElectronic bool) (int, error) {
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

func seedElectronicStatus(isElectronic bool) models.ElectronicStatus {
	if isElectronic {
		return models.ElectronicNoEnviada
	}

	return models.ElectronicNoAplica
}

// seedCustomerSnapshot congela los datos del cliente igual que lo hace la API
func seedCustomerSnapshot(party models.ThirdParty) *db.JSON[map[string]any] {
	snapshot := map[string]any{
		"document_type":           string(party.DocumentType),
		"document_number":         party.DocumentNumber,
		"name":                    party.Name,
		"email":                   party.Email,
		"phone":                   party.Cellphone,
		"address":                 party.Street,
		"organization_type":       party.OrganizationType,
		"tribute":                 party.Tribute,
		"fiscal_responsibilities": party.FiscalResponsibilities,
	}
	if party.DV != nil {
		snapshot["dv"] = *party.DV
	}
	if party.Company != nil {
		snapshot["company"] = *party.Company
	}
	if party.Municipality != nil {
		snapshot["municipality_code"] = party.Municipality.Code
	}

	value := db.NewJSON(snapshot)

	return &value
}

func buildSeedSaleLine(
	product models.Product,
	quantity numeric.Decimal,
	unitPrice float64,
	discount float64,
	taxResponsible bool,
) (seedSaleLine, error) {
	unitPrice = money.Round(unitPrice)
	discount = money.Round(discount)
	gross := money.Round(quantity.Float64() * unitPrice)
	if discount < 0 || discount > gross {
		return seedSaleLine{}, fmt.Errorf("descuento invalido para el producto %s", product.SKU)
	}

	totals := salesupport.Line(quantity, unitPrice, discount, product.TaxType, product.TaxRate, taxResponsible)

	return seedSaleLine{
		ProductID:    product.ID,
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
	total float64,
) ([]seedSalePayment, error) {
	if len(seed) == 0 {
		return nil, fmt.Errorf("la venta no tiene pagos")
	}

	var sum float64
	rows := make([]seedSalePayment, 0, len(seed))
	for _, payment := range seed {
		amount := money.Round(payment.Amount)
		if amount <= 0 {
			return nil, fmt.Errorf("el monto del pago debe ser mayor que cero")
		}

		row := payment
		row.Amount = amount
		switch payment.Method {
		case models.PaymentEfectivo:
			if payment.Received == nil || *payment.Received < amount {
				return nil, fmt.Errorf("el efectivo recibido no cubre el pago")
			}
			received := money.Round(*payment.Received)
			change := money.Round(received - amount)
			row.Received = &received
			row.Change = &change
		case models.PaymentTransferencia:
			if payment.Reference == nil || *payment.Reference == "" {
				return nil, fmt.Errorf("la transferencia necesita serial")
			}
		}

		sum += amount
		rows = append(rows, row)
	}

	if !money.Equal(sum, total) {
		return nil, fmt.Errorf("los pagos suman %.2f y el total es %.2f", sum, total)
	}

	return rows, nil
}
