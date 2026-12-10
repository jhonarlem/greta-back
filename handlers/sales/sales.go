package sales

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

type IndexRequest struct {
	Status           string `json:"status"`
	PaymentType      string `json:"payment_type"`
	ElectronicStatus string `json:"electronic_status"`
	OwnerID          string `json:"owner_id"`
	ConsultationID   string `json:"consultation_id"`
	From             string `json:"from"`
	To               string `json:"to"`
}

type PaymentRequest struct {
	Method    models.PaymentMethod `json:"method"`
	Amount    int64                `json:"amount"`
	Received  *int64               `json:"received"`
	Reference *string              `json:"reference" transform:"uppercase"`
}

func (f *PaymentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.PaymentEfectivo,
				models.PaymentTransferencia,
				models.PaymentTarjeta,
				models.PaymentNequi,
				models.PaymentDaviplata,
				models.PaymentOtro,
			).Message(mensajes.MetodoPagoInvalido),
		).Invalid(mensajes.MetodoPagoInvalido).Label("método de pago"),
		rule.Field(&f.Amount,
			rule.Required.Message(mensajes.Requerido),
			rule.Min(1).Message(mensajes.VentaMontoPago),
		).Invalid(mensajes.VentaMontoPago).Label("monto"),
		rule.Field(&f.Received,
			rule.Min(0).Message(mensajes.VentaEfectivoRecibido),
		).Invalid(mensajes.VentaEfectivoRecibido).Label("efectivo recibido"),
		rule.Field(&f.Reference, rule.Max(255).Message(mensajes.Maximo)).Label("serial"),
	)
}

type ItemRequest struct {
	ProductID uuid.UUID       `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
	Discount  int64           `json:"discount"`
}

func (f *ItemRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Product]().
				Where("is_active", true).
				Message(mensajes.ProductoInactivo),
		).Invalid(mensajes.ProductoInvalido).Label("producto"),
		rule.Field(&f.Quantity,
			rule.DecimalBetween(0, 2).Message(mensajes.CantidadDecimales),
			rule.Min(0.01).Message(mensajes.CantidadInvalida),
		).Invalid(mensajes.CantidadNumero).Label("cantidad"),
		rule.Field(&f.Discount,
			rule.Min(0).Message(mensajes.VentaDescuentoNegativo),
		).Label("descuento"),
	)
}

type StoreRequest struct {
	ConsultationID            *uuid.UUID           `json:"consultation_id"`
	OwnerID                   *uuid.UUID           `json:"owner_id"`
	CustomerName              *string              `json:"customer_name" transform:"uppercase"`
	CustomerDocumentType      *models.DocumentType `json:"customer_document_type"`
	CustomerDocumentNumber    *string              `json:"customer_document_number" transform:"uppercase"`
	CustomerDV                *int                 `json:"customer_dv"`
	CustomerEmail             *string              `json:"customer_email" transform:"lowercase"`
	CustomerAddress           *string              `json:"customer_address" transform:"uppercase"`
	CustomerPhone             *string              `json:"customer_phone"`
	CustomerMunicipalityCode  *string              `json:"customer_municipality_code"`
	CustomerLegalOrganization *string              `json:"customer_legal_organization" transform:"uppercase"`
	CustomerTribute           *string              `json:"customer_tribute" transform:"uppercase"`
	Payments                  []PaymentRequest     `json:"payments"`
	Items                     []ItemRequest        `json:"items"`
	Notes                     *string              `json:"notes" transform:"uppercase"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ConsultationID,
			model.Exists[models.Consultation]().Message(mensajes.ConsultaNoExiste),
		).Invalid(mensajes.ConsultaInvalida).Label("consulta"),
		rule.Field(&f.OwnerID,
			model.Exists[models.ThirdParty]().
				Where("is_owner", true).
				Where("is_active", true).
				Message(mensajes.PropietarioNoExiste),
		).Invalid(mensajes.PropietarioInvalido).Label("propietario"),
		rule.Field(&f.CustomerName, rule.Max(255).Message(mensajes.Maximo)).Label("nombre del cliente"),
		rule.Field(&f.CustomerDocumentType,
			rule.In(
				models.DocumentCC,
				models.DocumentCE,
				models.DocumentTI,
				models.DocumentPPT,
				models.DocumentNIT,
			).Message(mensajes.DocumentoInvalido),
		).Label("tipo de documento"),
		rule.Field(&f.CustomerDocumentNumber, rule.Max(30).Message(mensajes.Maximo)).Label("documento del cliente"),
		rule.Field(&f.CustomerDV,
			rule.Min(0).Message(mensajes.DigitoInvalido),
			rule.Max(9).Message(mensajes.DigitoInvalido),
		).Invalid(mensajes.DigitoEntero).Label("dígito de verificación"),
		rule.Field(&f.CustomerEmail, rule.Email.Message(mensajes.EmailInvalido)).Label("correo del cliente"),
		rule.Field(&f.CustomerAddress, rule.Max(255).Message(mensajes.Maximo)).Label("dirección del cliente"),
		rule.Field(&f.CustomerPhone, rule.Max(30).Message(mensajes.Maximo)).Label("teléfono del cliente"),
		rule.Field(&f.CustomerMunicipalityCode, rule.Max(10).Message(mensajes.Maximo)).Label("municipio del cliente"),
		rule.Field(&f.CustomerLegalOrganization, rule.Max(255).Message(mensajes.Maximo)).Label("organización legal"),
		rule.Field(&f.CustomerTribute, rule.Max(255).Message(mensajes.Maximo)).Label("tributo"),
		rule.Field(&f.Payments, rule.Max(20).Message("No puedes agregar más de 20 pagos")),
		rule.Field(&f.Items, rule.Max(50).Message("No puedes agregar más de 50 items")),
		rule.Field(&f.Notes, rule.Max(250).Message(mensajes.Maximo)).Label("observaciones"),
	)
}

type VoidRequest struct {
	Reason string `json:"reason" transform:"uppercase"`
}

func (f *VoidRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(500).Message(mensajes.Maximo),
		).Label("motivo"),
	)
}

type itemResponse struct {
	ID                 uuid.UUID           `json:"id"`
	Type               models.SaleItemType `json:"type"`
	ProductID          *uuid.UUID          `json:"product_id"`
	SKU                *string             `json:"sku"`
	Description        string              `json:"description"`
	Quantity           numeric.Decimal     `json:"quantity"`
	UnitPrice          int64               `json:"unit_price"`
	UnitCost           *int64              `json:"unit_cost"`
	Discount           int64               `json:"discount"`
	DiscountRate       numeric.Decimal     `json:"discount_rate"`
	TaxType            models.TaxType      `json:"tax_type"`
	TaxRate            int                 `json:"tax_rate"`
	BaseTotal          int64               `json:"base_total"`
	TaxTotal           int64               `json:"tax_total"`
	Total              int64               `json:"total"`
	ReturnedQuantity   numeric.Decimal     `json:"returned_quantity"`
	ReturnableQuantity numeric.Decimal     `json:"returnable_quantity"`
}

type paymentResponse struct {
	ID        uuid.UUID            `json:"id"`
	Method    models.PaymentMethod `json:"method"`
	Amount    int64                `json:"amount"`
	Received  *int64               `json:"received"`
	Change    *int64               `json:"change"`
	Reference *string              `json:"reference"`
}

type returnSummaryResponse struct {
	ID                uuid.UUID `json:"id"`
	ConsecutiveNumber string    `json:"consecutive_number"`
	RefundTotal       int64     `json:"refund_total"`
	CreatedAt         time.Time `json:"created_at"`
}

type saleResponse struct {
	ID                        uuid.UUID               `json:"id"`
	ConsecutiveNumber         string                  `json:"consecutive_number"`
	ConsultationID            *uuid.UUID              `json:"consultation_id"`
	PetID                     *uuid.UUID              `json:"pet_id"`
	PetName                   string                  `json:"pet_name"`
	OwnerID                   *uuid.UUID              `json:"owner_id"`
	CustomerName              *string                 `json:"customer_name"`
	CustomerDocumentType      *models.DocumentType    `json:"customer_document_type"`
	CustomerDocumentNumber    *string                 `json:"customer_document_number"`
	CustomerDV                *int                    `json:"customer_dv"`
	CustomerEmail             *string                 `json:"customer_email"`
	CustomerAddress           *string                 `json:"customer_address"`
	CustomerPhone             *string                 `json:"customer_phone"`
	CustomerMunicipalityCode  *string                 `json:"customer_municipality_code"`
	CustomerLegalOrganization *string                 `json:"customer_legal_organization"`
	CustomerTribute           *string                 `json:"customer_tribute"`
	IssuedByUserID            uuid.UUID               `json:"issued_by_user_id"`
	IssuedByName              string                  `json:"issued_by_name"`
	Status                    models.SaleStatus       `json:"status"`
	PaymentType               models.SalePaymentType  `json:"payment_type"`
	Subtotal                  int64                   `json:"subtotal"`
	DiscountTotal             int64                   `json:"discount_total"`
	TaxTotal                  int64                   `json:"tax_total"`
	Total                     int64                   `json:"total"`
	RefundedTotal             int64                   `json:"refunded_total"`
	ElectronicStatus          models.ElectronicStatus `json:"electronic_status"`
	ElectronicNumber          *string                 `json:"electronic_number"`
	ReferenceCode             *string                 `json:"reference_code"`
	FactusID                  *int64                  `json:"factus_id"`
	CUFE                      *string                 `json:"cufe"`
	QRCodeValue               *string                 `json:"qr_code_value"`
	ElectronicError           *string                 `json:"electronic_error"`
	ElectronicAttempts        int                     `json:"electronic_attempts"`
	ElectronicSentAt          *time.Time              `json:"electronic_sent_at"`
	ElectronicAcceptedAt      *time.Time              `json:"electronic_accepted_at"`
	VoidedByUserID            *uuid.UUID              `json:"voided_by_user_id"`
	VoidedByName              string                  `json:"voided_by_name"`
	VoidReason                *string                 `json:"void_reason"`
	VoidedAt                  *time.Time              `json:"voided_at"`
	Notes                     *string                 `json:"notes"`
	CreatedAt                 time.Time               `json:"created_at"`
	UpdatedAt                 time.Time               `json:"updated_at"`
	Items                     []itemResponse          `json:"items"`
	Payments                  []paymentResponse       `json:"payments"`
	Returns                   []returnSummaryResponse `json:"returns"`
}

func toResponse(r *web.Request, sale models.Sale) saleResponse {
	location := services.From(r).Location

	issuedByName := ""
	if sale.IssuedByUser != nil {
		issuedByName = sale.IssuedByUser.Name
	}

	voidedByName := ""
	if sale.VoidedByUser != nil {
		voidedByName = sale.VoidedByUser.Name
	}

	var petID *uuid.UUID
	petName := ""
	if sale.Consultation != nil && sale.Consultation.Pet != nil {
		value := sale.Consultation.Pet.ID
		petID = &value
		petName = sale.Consultation.Pet.Name
	}

	returned := make(map[uuid.UUID]numeric.Decimal)
	var refundedTotal int64
	returns := make([]returnSummaryResponse, 0, len(sale.Returns))
	for _, saleReturn := range sale.Returns {
		refundedTotal += saleReturn.RefundTotal
		returns = append(returns, returnSummaryResponse{
			ID:                saleReturn.ID,
			ConsecutiveNumber: saleReturn.ConsecutiveNumber,
			RefundTotal:       saleReturn.RefundTotal,
			CreatedAt:         saleReturn.CreatedAt.In(location),
		})
		for _, returnedItem := range saleReturn.Items {
			returned[returnedItem.SaleItemID] = returned[returnedItem.SaleItemID].Add(returnedItem.Quantity)
		}
	}
	sort.Slice(returns, func(i, j int) bool {
		return returns[i].ID.String() < returns[j].ID.String()
	})

	items := make([]itemResponse, 0, len(sale.Items))
	for _, item := range sale.Items {
		returnedQuantity := numeric.New(0, 2)
		if value, ok := returned[item.ID]; ok {
			returnedQuantity = value
		}
		returnableQuantity := item.Quantity.Sub(returnedQuantity)
		if returnableQuantity.Cmp(numeric.Decimal{}) < 0 {
			returnableQuantity = numeric.Decimal{}
		}

		items = append(items, itemResponse{
			ID:                 item.ID,
			Type:               item.Type,
			ProductID:          item.ProductID,
			SKU:                item.SKU,
			Description:        item.Description,
			Quantity:           item.Quantity,
			UnitPrice:          item.UnitPrice,
			UnitCost:           item.UnitCost,
			Discount:           item.Discount,
			DiscountRate:       item.DiscountRate,
			TaxType:            item.TaxType,
			TaxRate:            item.TaxRate,
			BaseTotal:          item.BaseTotal,
			TaxTotal:           item.TaxTotal,
			Total:              item.Total,
			ReturnedQuantity:   returnedQuantity,
			ReturnableQuantity: returnableQuantity,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID.String() < items[j].ID.String()
	})

	payments := make([]paymentResponse, 0, len(sale.Payments))
	for _, payment := range sale.Payments {
		payments = append(payments, paymentResponse{
			ID:        payment.ID,
			Method:    payment.Method,
			Amount:    payment.Amount,
			Received:  payment.Received,
			Change:    payment.Change,
			Reference: payment.Reference,
		})
	}
	sort.Slice(payments, func(i, j int) bool {
		return payments[i].ID.String() < payments[j].ID.String()
	})

	var electronicSentAt *time.Time
	if sale.ElectronicSentAt != nil {
		value := sale.ElectronicSentAt.In(location)
		electronicSentAt = &value
	}
	var electronicAcceptedAt *time.Time
	if sale.ElectronicAcceptedAt != nil {
		value := sale.ElectronicAcceptedAt.In(location)
		electronicAcceptedAt = &value
	}
	var voidedAt *time.Time
	if sale.VoidedAt != nil {
		value := sale.VoidedAt.In(location)
		voidedAt = &value
	}

	return saleResponse{
		ID:                        sale.ID,
		ConsecutiveNumber:         sale.ConsecutiveNumber,
		ConsultationID:            sale.ConsultationID,
		PetID:                     petID,
		PetName:                   petName,
		OwnerID:                   sale.OwnerID,
		CustomerName:              sale.CustomerName,
		CustomerDocumentType:      sale.CustomerDocumentType,
		CustomerDocumentNumber:    sale.CustomerDocumentNumber,
		CustomerDV:                sale.CustomerDV,
		CustomerEmail:             sale.CustomerEmail,
		CustomerAddress:           sale.CustomerAddress,
		CustomerPhone:             sale.CustomerPhone,
		CustomerMunicipalityCode:  sale.CustomerMunicipalityCode,
		CustomerLegalOrganization: sale.CustomerLegalOrganization,
		CustomerTribute:           sale.CustomerTribute,
		IssuedByUserID:            sale.IssuedByUserID,
		IssuedByName:              issuedByName,
		Status:                    sale.Status,
		PaymentType:               sale.PaymentType,
		Subtotal:                  sale.Subtotal,
		DiscountTotal:             sale.DiscountTotal,
		TaxTotal:                  sale.TaxTotal,
		Total:                     sale.Total,
		RefundedTotal:             refundedTotal,
		ElectronicStatus:          sale.ElectronicStatus,
		ElectronicNumber:          sale.ElectronicNumber,
		ReferenceCode:             sale.ReferenceCode,
		FactusID:                  sale.FactusID,
		CUFE:                      sale.CUFE,
		QRCodeValue:               sale.QRCodeValue,
		ElectronicError:           sale.ElectronicError,
		ElectronicAttempts:        sale.ElectronicAttempts,
		ElectronicSentAt:          electronicSentAt,
		ElectronicAcceptedAt:      electronicAcceptedAt,
		VoidedByUserID:            sale.VoidedByUserID,
		VoidedByName:              voidedByName,
		VoidReason:                sale.VoidReason,
		VoidedAt:                  voidedAt,
		Notes:                     sale.Notes,
		CreatedAt:                 sale.CreatedAt.In(location),
		UpdatedAt:                 sale.UpdatedAt.In(location),
		Items:                     items,
		Payments:                  payments,
		Returns:                   returns,
	}
}

// Index lista las ventas segun el rol
// El admin ve todo, el veterinario lo que emitio y el propietario lo suyo
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnySale()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Query[models.Sale]().
		With("owner", "issued_by_user", "voided_by_user", "consultation", "consultation.pet", "items", "payments", "returns", "returns.items")

	switch {
	case user.IsVeterinario():
		query = query.WhereEq("issued_by_user_id", user.ID)
	case !user.IsAdmin():
		owner, err := actions.OwnerForUser(r, user)
		if err != nil {
			return web.Fail(err)
		}
		if owner == nil {
			return web.Abortf(http.StatusForbidden, mensajes.PropietarioNoVinculado)
		}
		query = query.WhereEq("owner_id", owner.ID)
	}

	if filters.Status != "" {
		switch models.SaleStatus(filters.Status) {
		case models.SalePagado, models.SaleAnulado:
			query = query.WhereEq("status", filters.Status)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.EstadoVentaInvalido)
		}
	}

	if filters.PaymentType != "" {
		switch models.SalePaymentType(filters.PaymentType) {
		case models.SalePaymentEfectivo, models.SalePaymentTransferencia, models.SalePaymentTarjeta,
			models.SalePaymentNequi, models.SalePaymentDaviplata, models.SalePaymentMixto, models.SalePaymentOtro:
			query = query.WhereEq("payment_type", filters.PaymentType)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.TipoPagoInvalido)
		}
	}

	if filters.ElectronicStatus != "" {
		switch models.ElectronicStatus(filters.ElectronicStatus) {
		case models.ElectronicNoEnviada, models.ElectronicPendiente, models.ElectronicEnviada,
			models.ElectronicAceptada, models.ElectronicRechazada, models.ElectronicAnulada:
			query = query.WhereEq("electronic_status", filters.ElectronicStatus)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.EstadoElectronicoInvalido)
		}
	}

	if filters.OwnerID != "" {
		ownerID, err := uuid.Parse(filters.OwnerID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.PropietarioInvalido)
		}
		query = query.WhereEq("owner_id", ownerID)
	}

	if filters.ConsultationID != "" {
		consultationID, err := uuid.Parse(filters.ConsultationID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ConsultaInvalida)
		}
		query = query.WhereEq("consultation_id", consultationID)
	}

	fromDate, fail := parseFilterDate(filters.From, mensajes.FechaDesdeInvalida)
	if fail != nil {
		return fail
	}
	toDate, fail := parseFilterDate(filters.To, mensajes.FechaHastaInvalida)
	if fail != nil {
		return fail
	}
	location := services.From(r).Location
	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.RangoInvertido)
	}
	if fromDate != nil {
		query = query.Where("created_at", ">=", fromDate.In(location).UTC())
	}
	if toDate != nil {
		query = query.Where("created_at", "<", toDate.AddDays(1).In(location).UTC())
	}

	page, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(sale models.Sale) saleResponse {
		return toResponse(r, sale)
	}))
}

func Show(r *web.Request) *web.Response {
	sale, err := model.Query[models.Sale]().
		With("owner", "issued_by_user", "voided_by_user", "consultation", "consultation.pet", "items", "payments", "returns", "returns.items").
		FromRoute(r, "sale")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewSale(&sale)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, sale)})
}

// Store emite una venta desde una consulta o desde una venta directa
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateSale()); err != nil {
		return web.Fail(err)
	}

	if form.ConsultationID != nil {
		if form.OwnerID != nil || hasCustomerData(&form) || len(form.Items) > 0 {
			return web.Invalid("consultation_id", mensajes.VentaConsultaConItems)
		}
	} else {
		if form.OwnerID == nil {
			if form.CustomerName == nil || *form.CustomerName == "" {
				return web.Invalid("customer_name", mensajes.VentaClienteRequerido)
			}
		} else if hasCustomerData(&form) {
			return web.Invalid("owner_id", mensajes.VentaClienteRegistrado)
		}
		if len(form.Items) == 0 {
			return web.Invalid("items", mensajes.VentaSinItems)
		}
	}

	if len(form.Payments) == 0 {
		return web.Invalid("payments", mensajes.VentaSinPagos)
	}

	user := models.CurrentUser(r)
	payments := make([]actions.SalePaymentInput, 0, len(form.Payments))
	for _, payment := range form.Payments {
		payments = append(payments, actions.SalePaymentInput{
			Method:    payment.Method,
			Amount:    payment.Amount,
			Received:  payment.Received,
			Reference: payment.Reference,
		})
	}

	var sale models.Sale
	if form.ConsultationID != nil {
		sale, err = actions.CreateSaleFromConsultation(r, user, *form.ConsultationID, payments, form.Notes)
	} else {
		items := make([]actions.SaleItemInput, 0, len(form.Items))
		for _, item := range form.Items {
			items = append(items, actions.SaleItemInput{
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				Discount:  item.Discount,
			})
		}

		customer := actions.SaleCustomerInput{
			Name:              form.CustomerName,
			DocumentType:      form.CustomerDocumentType,
			DocumentNumber:    form.CustomerDocumentNumber,
			DV:                form.CustomerDV,
			Email:             form.CustomerEmail,
			Address:           form.CustomerAddress,
			Phone:             form.CustomerPhone,
			MunicipalityCode:  form.CustomerMunicipalityCode,
			LegalOrganization: form.CustomerLegalOrganization,
			Tribute:           form.CustomerTribute,
		}
		sale, err = actions.CreateSaleDirect(r, user, form.OwnerID, customer, items, payments, form.Notes)
	}
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrSaleConsultationExists):
			return web.Abortf(http.StatusConflict, mensajes.VentaDuplicada)
		case errors.Is(err, actions.ErrSaleNotOwnConsultation):
			return web.Abortf(http.StatusForbidden, mensajes.VentaSoloConsultaPropia)
		case errors.Is(err, actions.ErrSaleNoItems):
			return web.Invalid("items", mensajes.VentaSinItems)
		case errors.Is(err, actions.ErrSaleNoPayments):
			return web.Invalid("payments", mensajes.VentaSinPagos)
		case errors.Is(err, actions.ErrSalePaymentAmount):
			return web.Invalid("payments", mensajes.VentaMontoPago)
		case errors.Is(err, actions.ErrSalePaymentsTotal):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VentaPagosTotal)
		case errors.Is(err, actions.ErrSaleCashReceived):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VentaEfectivoRecibido)
		case errors.Is(err, actions.ErrSaleTransferReference):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VentaTransferenciaSerial)
		case errors.Is(err, actions.ErrSaleProductInactive):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoInactivo)
		case errors.Is(err, actions.ErrSaleProductNoPrice):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VentaProductoSinPrecio)
		case errors.Is(err, actions.ErrSaleOwner):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.PropietarioNoExiste)
		case errors.Is(err, actions.ErrSaleDiscount):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VentaDescuentoInvalido)
		case errors.Is(err, actions.ErrSaleCustomerName):
			return web.Invalid("customer_name", mensajes.VentaClienteRequerido)
		}

		var stockErr actions.InsufficientSaleStockError
		if errors.As(err, &stockErr) {
			return web.Abortf(http.StatusConflict, "%s %s", mensajes.StockInsuficiente, stockErr.ProductName)
		}

		return web.Fail(err)
	}

	loaded, err := loadSale(r, sale.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, loaded)}).WithStatus(http.StatusCreated)
}

// Void anula una venta pagada y deja la auditoria del admin
func Void(r *web.Request) *web.Response {
	form, err := r.Validate[VoidRequest]()
	if err != nil {
		return web.Fail(err)
	}

	sale, err := model.FromRoute[models.Sale](r, "sale")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.VoidSale(&sale)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if _, err := actions.VoidSale(r, user, sale.ID, form.Reason); err != nil {
		switch {
		case errors.Is(err, actions.ErrSaleVoided):
			return web.Abortf(http.StatusConflict, mensajes.VentaAnulada)
		case errors.Is(err, actions.ErrSaleReturnsExist):
			return web.Abortf(http.StatusConflict, mensajes.VentaDevolucionConDevoluciones)
		}
		return web.Fail(err)
	}

	loaded, err := loadSale(r, sale.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, loaded)})
}

func hasCustomerData(form *StoreRequest) bool {
	return form.CustomerName != nil ||
		form.CustomerDocumentType != nil ||
		form.CustomerDocumentNumber != nil ||
		form.CustomerDV != nil ||
		form.CustomerEmail != nil ||
		form.CustomerAddress != nil ||
		form.CustomerPhone != nil ||
		form.CustomerMunicipalityCode != nil ||
		form.CustomerLegalOrganization != nil ||
		form.CustomerTribute != nil
}

func parseFilterDate(value, message string) (*date.Date, *web.Response) {
	if value == "" {
		return nil, nil
	}

	parsed, err := date.Parse(value)
	if err != nil {
		return nil, web.Abortf(http.StatusUnprocessableEntity, "%s", message)
	}

	return &parsed, nil
}

func loadSale(ctx context.Context, id uuid.UUID) (models.Sale, error) {
	return model.Query[models.Sale]().
		With("owner", "issued_by_user", "voided_by_user", "consultation", "consultation.pet", "items", "payments", "returns", "returns.items").
		WhereEq("id", id).
		First(ctx)
}
