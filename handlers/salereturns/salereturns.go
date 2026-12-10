package salereturns

import (
	"context"
	"errors"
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
	ID           uuid.UUID       `json:"id"`
	SaleItemID   uuid.UUID       `json:"sale_item_id"`
	SKU          *string         `json:"sku"`
	Description  string          `json:"description"`
	Quantity     numeric.Decimal `json:"quantity"`
	UnitPrice    int64           `json:"unit_price"`
	Discount     int64           `json:"discount"`
	DiscountRate numeric.Decimal `json:"discount_rate"`
	TaxType      models.TaxType  `json:"tax_type"`
	TaxRate      int             `json:"tax_rate"`
	BaseTotal    int64           `json:"base_total"`
	TaxTotal     int64           `json:"tax_total"`
	Total        int64           `json:"total"`
}

type saleReturnResponse struct {
	ID                    uuid.UUID                   `json:"id"`
	ConsecutiveNumber     string                      `json:"consecutive_number"`
	ReferenceCode         string                      `json:"reference_code"`
	SaleID                uuid.UUID                   `json:"sale_id"`
	SaleConsecutiveNumber string                      `json:"sale_consecutive_number"`
	Reason                string                      `json:"reason"`
	RefundMethod          string                      `json:"refund_method"`
	RefundSubtotal        int64                       `json:"refund_subtotal"`
	RefundDiscountTotal   int64                       `json:"refund_discount_total"`
	RefundTaxTotal        int64                       `json:"refund_tax_total"`
	RefundTotal           int64                       `json:"refund_total"`
	CorrectionConceptCode models.SaleReturnCorrection `json:"correction_concept_code"`
	CorrectionConceptName string                      `json:"correction_concept_name"`
	CustomizationID       int                         `json:"customization_id"`
	BillNumber            *string                     `json:"bill_number"`
	ElectronicStatus      models.ElectronicStatus     `json:"electronic_status"`
	ElectronicNumber      *string                     `json:"electronic_number"`
	FactusID              *int64                      `json:"factus_id"`
	CUFE                  *string                     `json:"cufe"`
	QRCodeValue           *string                     `json:"qr_code_value"`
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
		var sku *string
		description := ""
		if item.SaleItem != nil {
			sku = item.SaleItem.SKU
			description = item.SaleItem.Description
		}

		items = append(items, itemResponse{
			ID:           item.ID,
			SaleItemID:   item.SaleItemID,
			SKU:          sku,
			Description:  description,
			Quantity:     item.Quantity,
			UnitPrice:    item.UnitPrice,
			Discount:     item.Discount,
			DiscountRate: item.DiscountRate,
			TaxType:      item.TaxType,
			TaxRate:      item.TaxRate,
			BaseTotal:    item.BaseTotal,
			TaxTotal:     item.TaxTotal,
			Total:        item.Total,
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
		CorrectionConceptCode: saleReturn.CorrectionConceptCode,
		CorrectionConceptName: saleReturn.CorrectionConceptCode.Name(),
		CustomizationID:       saleReturn.CustomizationID,
		BillNumber:            saleReturn.BillNumber,
		ElectronicStatus:      saleReturn.ElectronicStatus,
		ElectronicNumber:      saleReturn.ElectronicNumber,
		FactusID:              saleReturn.FactusID,
		CUFE:                  saleReturn.CUFE,
		QRCodeValue:           saleReturn.QRCodeValue,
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
		With("items", "items.sale_item", "processed_by_user").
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
		With("sale", "items", "items.sale_item", "processed_by_user").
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
		case errors.Is(err, actions.ErrSaleReturnAccepted):
			return web.Abortf(http.StatusConflict, mensajes.VentaDevolucionAceptada)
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
		With("sale", "items", "items.sale_item", "processed_by_user").
		WhereEq("id", id).
		First(ctx)
}
