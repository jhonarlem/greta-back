package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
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
// No se guarda en la base: se deduce de los pagos de la venta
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

// ElectronicStatus es el estado de la factura electronica ante la DIAN
// no_aplica marca las ventas del POS interno que nunca se envian a Factus
type ElectronicStatus string

const (
	ElectronicNoAplica  ElectronicStatus = "no_aplica"
	ElectronicNoEnviada ElectronicStatus = "no_enviada"
	ElectronicPendiente ElectronicStatus = "pendiente"
	ElectronicEnviada   ElectronicStatus = "enviada"
	ElectronicAceptada  ElectronicStatus = "aceptada"
	ElectronicRechazada ElectronicStatus = "rechazada"
	ElectronicAnulada   ElectronicStatus = "anulada"
)

// PaymentTypeForPayments deduce el tipo de pago a partir de los pagos guardados
// Un solo medio queda con ese medio y varios medios quedan como mixto
func PaymentTypeForPayments(payments []SalePayment) SalePaymentType {
	if len(payments) == 0 {
		return ""
	}
	if len(payments) > 1 {
		return SalePaymentMixto
	}

	switch payments[0].Method {
	case PaymentEfectivo:
		return SalePaymentEfectivo
	case PaymentTransferencia:
		return SalePaymentTransferencia
	case PaymentTarjeta:
		return SalePaymentTarjeta
	case PaymentNequi:
		return SalePaymentNequi
	case PaymentDaviplata:
		return SalePaymentDaviplata
	default:
		return SalePaymentOtro
	}
}

// Sale es la venta de la clinica en modo hibrido
// Las ventas del POS quedan internas y las electronicas guardan la respuesta de Factus v2
// El cliente vive en third_parties por owner_id y se congela en customer_snapshot
type Sale struct {
	ID                   uuid.UUID                `json:"id"`
	ConsecutiveNumber    string                   `json:"consecutive_number"`
	ConsultationID       *uuid.UUID               `json:"consultation_id"`
	OwnerID              uuid.UUID                `json:"owner_id"`
	IssuedByUserID       uuid.UUID                `json:"issued_by_user_id"`
	IsElectronic         bool                     `json:"is_electronic" db:",default"`
	ElectronicStatus     ElectronicStatus         `json:"electronic_status" db:",default"`
	ReferenceCode        *string                  `json:"reference_code"`
	ElectronicNumber     *string                  `json:"electronic_number"`
	CUFE                 *string                  `json:"cufe"`
	QRCodeValue          *string                  `json:"qr_code_value"`
	PublicURL            *string                  `json:"public_url"`
	ElectronicError      *string                  `json:"electronic_error"`
	ElectronicAttempts   int                      `json:"electronic_attempts" db:",default"`
	ElectronicSentAt     *time.Time               `json:"electronic_sent_at"`
	ElectronicAcceptedAt *time.Time               `json:"electronic_accepted_at"`
	ElectronicRequest    *db.JSON[map[string]any] `json:"electronic_request"`
	ElectronicResponse   *db.JSON[map[string]any] `json:"electronic_response"`
	DueDate              *date.Date               `json:"due_date"`
	Status               SaleStatus               `json:"status" db:",default"`
	Subtotal             int64                    `json:"subtotal"`
	DiscountTotal        int64                    `json:"discount_total"`
	TaxTotal             int64                    `json:"tax_total"`
	Total                int64                    `json:"total"`
	CustomerSnapshot     *db.JSON[map[string]any] `json:"customer_snapshot"`
	VoidedByUserID       *uuid.UUID               `json:"voided_by_user_id"`
	VoidReason           *string                  `json:"void_reason"`
	VoidedAt             *time.Time               `json:"voided_at"`
	Notes                *string                  `json:"notes"`
	CreatedAt            time.Time                `json:"created_at"`
	UpdatedAt            time.Time                `json:"updated_at"`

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
// El producto es obligatorio y de el salen el tipo y el sku
type SaleItem struct {
	ID           uuid.UUID       `json:"id"`
	SaleID       uuid.UUID       `json:"sale_id"`
	ProductID    uuid.UUID       `json:"product_id"`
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
