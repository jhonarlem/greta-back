package models

import (
	"time"
	"uuid"
)

// ClinicSetting es la configuracion singleton de la veterinaria
// Define si la clinica factura electronicamente y los prefijos de los consecutivos
type ClinicSetting struct {
	ID                           uuid.UUID `json:"id"`
	BusinessName                 string    `json:"business_name"`
	TradeName                    *string   `json:"trade_name"`
	NIT                          string    `json:"nit"`
	DV                           *int      `json:"dv"`
	EconomicActivity             *string   `json:"economic_activity"`
	Address                      string    `json:"address"`
	Phone                        string    `json:"phone"`
	Email                        string    `json:"email"`
	MunicipalityID               uuid.UUID `json:"municipality_id"`
	LogoURL                      *string   `json:"logo_url"`
	IsElectronicInvoicingEnabled bool      `json:"is_electronic_invoicing_enabled" db:",default"`
	FactusNumberingRangeID       *int      `json:"factus_numbering_range_id"`
	FactusCreditNoteRangeID      *int      `json:"factus_credit_note_range_id"`
	PosPrefix                    string    `json:"pos_prefix" db:",default"`
	ElectronicPrefix             string    `json:"electronic_prefix" db:",default"`
	ReturnPrefix                 string    `json:"return_prefix" db:",default"`
	CreatedAt                    time.Time `json:"created_at"`
	UpdatedAt                    time.Time `json:"updated_at"`

	Municipality *Municipality `json:"municipality,omitzero" model:"belongs_to"`
}

func (ClinicSetting) TableName() string {
	return "clinic_settings"
}
