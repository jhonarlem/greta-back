package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// PaymentMethod son los metodos con los que se puede pagar una venta
type PaymentMethod string

const (
	PaymentEfectivo      PaymentMethod = "efectivo"
	PaymentTransferencia PaymentMethod = "transferencia"
	PaymentTarjeta       PaymentMethod = "tarjeta"
	PaymentNequi         PaymentMethod = "nequi"
	PaymentDaviplata     PaymentMethod = "daviplata"
	PaymentOtro          PaymentMethod = "otro"
)

// SalePaymentType resume si la venta fue de contado con un solo medio o mixta
type SalePaymentType string

const (
	SalePaymentEfectivo      SalePaymentType = "efectivo"
	SalePaymentTransferencia SalePaymentType = "transferencia"
	SalePaymentTarjeta       SalePaymentType = "tarjeta"
	SalePaymentNequi         SalePaymentType = "nequi"
	SalePaymentDaviplata     SalePaymentType = "daviplata"
	SalePaymentMixto         SalePaymentType = "mixto"
	SalePaymentOtro          SalePaymentType = "otro"
)

// SaleStatus es el estado interno de la venta
type SaleStatus string

const (
	SalePagado  SaleStatus = "pagado"
	SaleAnulado SaleStatus = "anulado"
)

// SaleItemType separa productos de servicios en las lineas
type SaleItemType string

const (
	SaleItemProducto SaleItemType = "producto"
	SaleItemServicio SaleItemType = "servicio"
)

// ElectronicStatus es el estado de la factura electronica ante la DIAN
type ElectronicStatus string

const (
	ElectronicNoEnviada ElectronicStatus = "no_enviada"
	ElectronicPendiente ElectronicStatus = "pendiente"
	ElectronicEnviada   ElectronicStatus = "enviada"
	ElectronicAceptada  ElectronicStatus = "aceptada"
	ElectronicRechazada ElectronicStatus = "rechazada"
	ElectronicAnulada   ElectronicStatus = "anulada"
)

// Sale es la venta interna de una consulta o de una venta directa
// Guarda el snapshot del cliente y los campos opcionales de la factura electronica
type Sale struct {
	ID                        uuid.UUID                `json:"id"`
	ConsecutiveNumber         string                   `json:"consecutive_number"`
	ConsultationID            *uuid.UUID               `json:"consultation_id"`
	OwnerID                   *uuid.UUID               `json:"owner_id"`
	CustomerName              *string                  `json:"customer_name"`
	CustomerDocumentType      *DocumentType            `json:"customer_document_type"`
	CustomerDocumentNumber    *string                  `json:"customer_document_number"`
	CustomerDV                *int                     `json:"customer_dv"`
	CustomerEmail             *string                  `json:"customer_email"`
	CustomerAddress           *string                  `json:"customer_address"`
	CustomerPhone             *string                  `json:"customer_phone"`
	CustomerMunicipalityCode  *string                  `json:"customer_municipality_code"`
	CustomerLegalOrganization *string                  `json:"customer_legal_organization"`
	CustomerTribute           *string                  `json:"customer_tribute"`
	IssuedByUserID            uuid.UUID                `json:"issued_by_user_id"`
	Status                    SaleStatus               `json:"status" db:",default"`
	PaymentType               SalePaymentType          `json:"payment_type"`
	Subtotal                  int64                    `json:"subtotal"`
	DiscountTotal             int64                    `json:"discount_total"`
	TaxTotal                  int64                    `json:"tax_total"`
	Total                     int64                    `json:"total"`
	ElectronicStatus          ElectronicStatus         `json:"electronic_status" db:",default"`
	ElectronicNumber          *string                  `json:"electronic_number"`
	ReferenceCode             *string                  `json:"reference_code"`
	FactusID                  *int64                   `json:"factus_id"`
	CUFE                      *string                  `json:"cufe"`
	QRCodeValue               *string                  `json:"qr_code_value"`
	ElectronicError           *string                  `json:"electronic_error"`
	ElectronicAttempts        int                      `json:"electronic_attempts" db:",default"`
	ElectronicSentAt          *time.Time               `json:"electronic_sent_at"`
	ElectronicAcceptedAt      *time.Time               `json:"electronic_accepted_at"`
	ElectronicRequest         *db.JSON[map[string]any] `json:"electronic_request"`
	ElectronicResponse        *db.JSON[map[string]any] `json:"electronic_response"`
	VoidedByUserID            *uuid.UUID               `json:"voided_by_user_id"`
	VoidReason                *string                  `json:"void_reason"`
	VoidedAt                  *time.Time               `json:"voided_at"`
	Notes                     *string                  `json:"notes"`
	CreatedAt                 time.Time                `json:"created_at"`
	UpdatedAt                 time.Time                `json:"updated_at"`

	Owner        *ThirdParty   `json:"owner,omitzero" model:"belongs_to"`
	IssuedByUser *User         `json:"issued_by_user,omitzero" model:"belongs_to"`
	VoidedByUser *User         `json:"voided_by_user,omitzero" model:"belongs_to"`
	Consultation *Consultation `json:"consultation,omitzero" model:"belongs_to"`
	Items        []SaleItem    `json:"items,omitzero" model:"has_many"`
	Payments     []SalePayment `json:"payments,omitzero" model:"has_many"`
	Returns      []SaleReturn  `json:"returns,omitzero" model:"has_many"`
}

func (Sale) TableName() string {
	return "sales"
}

// SaleItem es una linea con precio costo impuestos y descuento congelados
type SaleItem struct {
	ID           uuid.UUID       `json:"id"`
	SaleID       uuid.UUID       `json:"sale_id"`
	Type         SaleItemType    `json:"type"`
	ProductID    *uuid.UUID      `json:"product_id"`
	SKU          *string         `json:"sku"`
	Description  string          `json:"description"`
	Quantity     numeric.Decimal `json:"quantity"`
	UnitPrice    int64           `json:"unit_price"`
	UnitCost     *int64          `json:"unit_cost"`
	Discount     int64           `json:"discount"`
	DiscountRate numeric.Decimal `json:"discount_rate"`
	TaxType      TaxType         `json:"tax_type"`
	TaxRate      int             `json:"tax_rate"`
	BaseTotal    int64           `json:"base_total"`
	TaxTotal     int64           `json:"tax_total"`
	Total        int64           `json:"total"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

func (SaleItem) TableName() string {
	return "sale_items"
}

// SalePayment es un pago de la venta con su serial cuando aplica
type SalePayment struct {
	ID        uuid.UUID     `json:"id"`
	SaleID    uuid.UUID     `json:"sale_id"`
	Method    PaymentMethod `json:"method"`
	Amount    int64         `json:"amount"`
	Received  *int64        `json:"received"`
	Change    *int64        `json:"change"`
	Reference *string       `json:"reference"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

func (SalePayment) TableName() string {
	return "sale_payments"
}

// SaleCounter guarda el ultimo consecutivo y se bloquea en cada emision
type SaleCounter struct {
	ID         int64     `json:"id"`
	LastNumber int       `json:"last_number"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (SaleCounter) TableName() string {
	return "sale_counters"
}
