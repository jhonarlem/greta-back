package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// SaleReturn es el documento interno de una devolucion parcial o total
// No cambia la venta original y el reembolso siempre es en efectivo
// En ventas electronicas la nota credito queda lista para Factus v2
type SaleReturn struct {
	ID                    uuid.UUID                `json:"id"`
	ConsecutiveNumber     string                   `json:"consecutive_number"`
	ReferenceCode         *string                  `json:"reference_code"`
	SaleID                uuid.UUID                `json:"sale_id"`
	Reason                string                   `json:"reason"`
	RefundSubtotal        int64                    `json:"refund_subtotal"`
	RefundDiscountTotal   int64                    `json:"refund_discount_total"`
	RefundTaxTotal        int64                    `json:"refund_tax_total"`
	RefundTotal           int64                    `json:"refund_total"`
	IsElectronic          bool                     `json:"is_electronic" db:",default"`
	ElectronicStatus      ElectronicStatus         `json:"electronic_status" db:",default"`
	CorrectionConceptCode SaleReturnCorrection     `json:"correction_concept_code"`
	CustomizationID       int                      `json:"customization_id"`
	BillNumber            *string                  `json:"bill_number"`
	ElectronicNumber      *string                  `json:"electronic_number"`
	CUFE                  *string                  `json:"cufe"`
	QRCodeValue           *string                  `json:"qr_code_value"`
	PublicURL             *string                  `json:"public_url"`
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

// SaleReturnItem es una linea devuelta con sus totales
// El precio el descuento y los impuestos quedan congelados en sale_items
type SaleReturnItem struct {
	ID           uuid.UUID       `json:"id"`
	SaleReturnID uuid.UUID       `json:"sale_return_id"`
	SaleItemID   uuid.UUID       `json:"sale_item_id"`
	Quantity     numeric.Decimal `json:"quantity"`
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
