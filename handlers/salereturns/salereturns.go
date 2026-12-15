package salereturns

import (
	"context"
	"errors"
	"math"
	"net/http"
	"sort"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
)

type ItemRequest struct {
	SaleItemID uuid.UUID       `json:"sale_item_id"`
	Quantity   numeric.Decimal `json:"quantity"`
}

func (f *ItemRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SaleItemID,
			rule.Required.Message(mensajes.Requerido),
		).Invalid(mensajes.VentaDevolucionLineaInvalida).Label("línea"),
		rule.Field(&f.Quantity,
			rule.DecimalBetween(0, 2).Message(mensajes.CantidadDecimales),
			rule.Min(0.01).Message(mensajes.VentaDevolucionCantidad),
		).Invalid(mensajes.CantidadNumero).Label("cantidad"),
	)
}

type StoreRequest struct {
	Reason string        `json:"reason" transform:"uppercase"`
	Items  []ItemRequest `json:"items"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(500).Message(mensajes.Maximo),
		).Label("motivo"),
		rule.Field(&f.Items, rule.Max(50).Message("No puedes devolver más de 50 líneas")),
	)
}

type itemResponse struct {
	ID          uuid.UUID       `json:"id"`
	SaleItemID  uuid.UUID       `json:"sale_item_id"`
	ProductID   uuid.UUID       `json:"product_id"`
	SKU         string          `json:"sku"`
	Description string          `json:"description"`
	Quantity    numeric.Decimal `json:"quantity"`
	UnitPrice   int64           `json:"unit_price"`
	Discount    int64           `json:"discount"`
	TaxType     models.TaxType  `json:"tax_type"`
	TaxRate     int             `json:"tax_rate"`
	BaseTotal   int64           `json:"base_total"`
	TaxTotal    int64           `json:"tax_total"`
	Total       int64           `json:"total"`
}

type saleReturnResponse struct {
	ID                    uuid.UUID                   `json:"id"`
	ConsecutiveNumber     string                      `json:"consecutive_number"`
	ReferenceCode         *string                     `json:"reference_code"`
	SaleID                uuid.UUID                   `json:"sale_id"`
	SaleConsecutiveNumber string                      `json:"sale_consecutive_number"`
	Reason                string                      `json:"reason"`
	RefundMethod          string                      `json:"refund_method"`
	RefundSubtotal        int64                       `json:"refund_subtotal"`
	RefundDiscountTotal   int64                       `json:"refund_discount_total"`
	RefundTaxTotal        int64                       `json:"refund_tax_total"`
	RefundTotal           int64                       `json:"refund_total"`
	IsElectronic          bool                        `json:"is_electronic"`
	ElectronicStatus      models.ElectronicStatus     `json:"electronic_status"`
	CorrectionConceptCode models.SaleReturnCorrection `json:"correction_concept_code"`
	CorrectionConceptName string                      `json:"correction_concept_name"`
	CustomizationID       int                         `json:"customization_id"`
	BillNumber            *string                     `json:"bill_number"`
	ElectronicNumber      *string                     `json:"electronic_number"`
	CUFE                  *string                     `json:"cufe"`
	QRCodeValue           *string                     `json:"qr_code_value"`
	PublicURL             *string                     `json:"public_url"`
	ElectronicError       *string                     `json:"electronic_error"`
	ElectronicAttempts    int                         `json:"electronic_attempts"`
	ElectronicSentAt      *time.Time                  `json:"electronic_sent_at"`
	ElectronicAcceptedAt  *time.Time                  `json:"electronic_accepted_at"`
	ProcessedByUserID     uuid.UUID                   `json:"processed_by_user_id"`
	ProcessedByName       string                      `json:"processed_by_name"`
	CreatedAt             time.Time                   `json:"created_at"`
	UpdatedAt             time.Time                   `json:"updated_at"`
	Items                 []itemResponse              `json:"items"`
}

func toResponse(r *web.Request, saleReturn models.SaleReturn) saleReturnResponse {
	location := services.From(r).Location

	saleConsecutive := ""
	if saleReturn.Sale != nil {
		saleConsecutive = saleReturn.Sale.ConsecutiveNumber
	}

	processedByName := ""
	if saleReturn.ProcessedByUser != nil {
		processedByName = saleReturn.ProcessedByUser.Name
	}

	items := make([]itemResponse, 0, len(saleReturn.Items))
	for _, item := range saleReturn.Items {
		// El precio y los impuestos viven congelados en la linea original de la venta
		productID := uuid.Nil()
		sku := ""
		description := ""
		unitPrice := int64(0)
		taxType := models.TaxExento
		taxRate := 0
		if item.SaleItem != nil {
			productID = item.SaleItem.ProductID
			description = item.SaleItem.Description
			unitPrice = item.SaleItem.UnitPrice
			taxType = item.SaleItem.TaxType
			taxRate = item.SaleItem.TaxRate
			if item.SaleItem.Product != nil {
				sku = item.SaleItem.Product.SKU
			}
		}

		gross := int64(math.Round(item.Quantity.Float64() * float64(unitPrice)))
		discount := maxInt64(gross-item.Total, 0)

		items = append(items, itemResponse{
			ID:          item.ID,
			SaleItemID:  item.SaleItemID,
			ProductID:   productID,
			SKU:         sku,
			Description: description,
			Quantity:    item.Quantity,
			UnitPrice:   unitPrice,
			TaxType:     taxType,
			TaxRate:     taxRate,
			BaseTotal:   item.BaseTotal,
			TaxTotal:    item.TaxTotal,
			Total:       item.Total,
			// el descuento no se guarda: sale del bruto congelado menos el total devuelto
			Discount: discount,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID.String() < items[j].ID.String()
	})

	var electronicSentAt *time.Time
	if saleReturn.ElectronicSentAt != nil {
		value := saleReturn.ElectronicSentAt.In(location)
		electronicSentAt = &value
	}
	var electronicAcceptedAt *time.Time
	if saleReturn.ElectronicAcceptedAt != nil {
		value := saleReturn.ElectronicAcceptedAt.In(location)
		electronicAcceptedAt = &value
	}

	return saleReturnResponse{
		ID:                    saleReturn.ID,
		ConsecutiveNumber:     saleReturn.ConsecutiveNumber,
		ReferenceCode:         saleReturn.ReferenceCode,
		SaleID:                saleReturn.SaleID,
		SaleConsecutiveNumber: saleConsecutive,
		Reason:                saleReturn.Reason,
		RefundMethod:          "efectivo",
		RefundSubtotal:        saleReturn.RefundSubtotal,
		RefundDiscountTotal:   saleReturn.RefundDiscountTotal,
		RefundTaxTotal:        saleReturn.RefundTaxTotal,
		RefundTotal:           saleReturn.RefundTotal,
		IsElectronic:          saleReturn.IsElectronic,
		ElectronicStatus:      saleReturn.ElectronicStatus,
		CorrectionConceptCode: saleReturn.CorrectionConceptCode,
		CorrectionConceptName: saleReturn.CorrectionConceptCode.Name(),
		CustomizationID:       saleReturn.CustomizationID,
		BillNumber:            saleReturn.BillNumber,
		ElectronicNumber:      saleReturn.ElectronicNumber,
		CUFE:                  saleReturn.CUFE,
		QRCodeValue:           saleReturn.QRCodeValue,
		PublicURL:             saleReturn.PublicURL,
		ElectronicError:       saleReturn.ElectronicError,
		ElectronicAttempts:    saleReturn.ElectronicAttempts,
		ElectronicSentAt:      electronicSentAt,
		ElectronicAcceptedAt:  electronicAcceptedAt,
		ProcessedByUserID:     saleReturn.ProcessedByUserID,
		ProcessedByName:       processedByName,
		CreatedAt:             saleReturn.CreatedAt.In(location),
		UpdatedAt:             saleReturn.UpdatedAt.In(location),
		Items:                 items,
	}
}

// Index lista las devoluciones de una venta
func Index(r *web.Request) *web.Response {
	sale, err := model.FromRoute[models.Sale](r, "sale")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewSale(&sale)); err != nil {
		return web.Fail(err)
	}

	page, err := model.Query[models.SaleReturn]().
		With("items", "items.sale_item", "items.sale_item.product", "processed_by_user").
		WhereEq("sale_id", sale.ID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(saleReturn models.SaleReturn) saleReturnResponse {
		saleReturn.Sale = &sale
		return toResponse(r, saleReturn)
	}))
}

// Show devuelve una devolucion con su venta y sus lineas
func Show(r *web.Request) *web.Response {
	saleReturn, err := model.Query[models.SaleReturn]().
		With("sale", "items", "items.sale_item", "items.sale_item.product", "processed_by_user").
		FromRoute(r, "saleReturn")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewSaleReturn(&saleReturn)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, saleReturn)})
}

// Store registra una devolucion parcial o total sobre una venta
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	sale, err := model.FromRoute[models.Sale](r, "sale")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateSaleReturn(&sale)); err != nil {
		return web.Fail(err)
	}

	if len(form.Items) == 0 {
		return web.Invalid("items", mensajes.VentaDevolucionSinLineas)
	}

	inputs := make([]actions.SaleReturnItemInput, 0, len(form.Items))
	for _, item := range form.Items {
		inputs = append(inputs, actions.SaleReturnItemInput{
			SaleItemID: item.SaleItemID,
			Quantity:   item.Quantity,
		})
	}

	user := models.CurrentUser(r)
	saleReturn, err := actions.CreateSaleReturn(r, user, sale.ID, form.Reason, inputs)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrSaleReturnVoided):
			return web.Abortf(http.StatusConflict, mensajes.VentaDevolucionAnulada)
		case errors.Is(err, actions.ErrSaleReturnNoItems):
			return web.Invalid("items", mensajes.VentaDevolucionSinLineas)
		case errors.Is(err, actions.ErrSaleReturnItemNotFound):
			return web.Invalid("items", mensajes.VentaDevolucionLineaAjena)
		case errors.Is(err, actions.ErrSaleReturnQuantity):
			return web.Invalid("items", mensajes.VentaDevolucionCantidad)
		case errors.Is(err, actions.ErrSaleReturnQuantityExceeded):
			return web.Invalid("items", mensajes.VentaDevolucionCantidadExcedida)
		}

		return web.Fail(err)
	}

	loaded, err := loadSaleReturn(r, saleReturn.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, loaded)}).WithStatus(http.StatusCreated)
}

func loadSaleReturn(ctx context.Context, id uuid.UUID) (models.SaleReturn, error) {
	return model.Query[models.SaleReturn]().
		With("sale", "items", "items.sale_item", "items.sale_item.product", "processed_by_user").
		WhereEq("id", id).
		First(ctx)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
