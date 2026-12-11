package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// SaleReturnCorrection es el concepto de correccion de la nota credito
type SaleReturnCorrection int

const (
	SaleReturnPartialReturn SaleReturnCorrection = 1
	SaleReturnFullAnnulment SaleReturnCorrection = 2
)

func (c SaleReturnCorrection) Name() string {
	switch c {
	case SaleReturnPartialReturn:
		return "Devolución parcial de los bienes y/o no aceptación parcial del servicio"
	case SaleReturnFullAnnulment:
		return "Anulación de factura electrónica"
	default:
		return ""
	}
}

// SaleReturn es el documento interno de una devolucion parcial o total
// No cambia la venta original y deja listos los campos de la nota credito
type SaleReturn struct {
	ID                    uuid.UUID                `json:"id"`
	ConsecutiveNumber     string                   `json:"consecutive_number"`
	ReferenceCode         string                   `json:"reference_code"`
	SaleID                uuid.UUID                `json:"sale_id"`
	Reason                string                   `json:"reason"`
	RefundSubtotal        int64                    `json:"refund_subtotal"`
	RefundDiscountTotal   int64                    `json:"refund_discount_total"`
	RefundTaxTotal        int64                    `json:"refund_tax_total"`
	RefundTotal           int64                    `json:"refund_total"`
	CorrectionConceptCode SaleReturnCorrection     `json:"correction_concept_code"`
	CustomizationID       int                      `json:"customization_id"`
	BillNumber            *string                  `json:"bill_number"`
	ElectronicStatus      ElectronicStatus         `json:"electronic_status" db:",default"`
	ElectronicNumber      *string                  `json:"electronic_number"`
	FactusID              *int64                   `json:"factus_id"`
	CUFE                  *string                  `json:"cufe"`
	QRCodeValue           *string                  `json:"qr_code_value"`
	ElectronicError       *string                  `json:"electronic_error"`
	ElectronicAttempts    int                      `json:"electronic_attempts" db:",default"`
	ElectronicSentAt      *time.Time               `json:"electronic_sent_at"`
	ElectronicAcceptedAt  *time.Time               `json:"electronic_accepted_at"`
	ElectronicRequest     *db.JSON[map[string]any] `json:"electronic_request"`
	ElectronicResponse    *db.JSON[map[string]any] `json:"electronic_response"`
	ProcessedByUserID     uuid.UUID                `json:"processed_by_user_id"`
	CreatedAt             time.Time                `json:"created_at"`
	UpdatedAt             time.Time                `json:"updated_at"`

	Sale            *Sale            `json:"sale,omitzero" model:"belongs_to"`
	ProcessedByUser *User            `json:"processed_by_user,omitzero" model:"belongs_to"`
	Items           []SaleReturnItem `json:"items,omitzero" model:"has_many"`
}

func (SaleReturn) TableName() string {
	return "sale_returns"
}

// SaleReturnItem es una linea devuelta con el precio y los impuestos de la venta original
type SaleReturnItem struct {
	ID           uuid.UUID       `json:"id"`
	SaleReturnID uuid.UUID       `json:"sale_return_id"`
	SaleItemID   uuid.UUID       `json:"sale_item_id"`
	Quantity     numeric.Decimal `json:"quantity"`
	UnitPrice    int64           `json:"unit_price"`
	Discount     int64           `json:"discount"`
	DiscountRate numeric.Decimal `json:"discount_rate"`
	TaxType      TaxType         `json:"tax_type"`
	TaxRate      int             `json:"tax_rate"`
	BaseTotal    int64           `json:"base_total"`
	TaxTotal     int64           `json:"tax_total"`
	Total        int64           `json:"total"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	SaleItem *SaleItem `json:"sale_item,omitzero" model:"belongs_to"`
}

func (SaleReturnItem) TableName() string {
	return "sale_return_items"
}

// SaleReturnCounter guarda el ultimo consecutivo de devoluciones
type SaleReturnCounter struct {
	ID         int64     `json:"id"`
	LastNumber int       `json:"last_number"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (SaleReturnCounter) TableName() string {
	return "sale_return_counters"
}
