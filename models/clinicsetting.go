package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
)

const (
	OrganizationPersonaNatural  = "PERSONA NATURAL"
	OrganizationPersonaJuridica = "PERSONA JURIDICA"
)

const (
	FiscalResponsibilityGranContribuyente  = "O-13"
	FiscalResponsibilityAutorretenedor     = "O-15"
	FiscalResponsibilityAgenteRetencionIVA = "O-23"
	FiscalResponsibilityRegimenSimple      = "O-47"
	FiscalResponsibilityNoResponsable      = "R-99-PN"
)

// ClinicSetting es la configuracion singleton de la veterinaria
// Guarda los datos generales, la facturacion electronica y la informacion fiscal de la empresa
type ClinicSetting struct {
	ID                           uuid.UUID         `json:"id"`
	BusinessName                 string            `json:"business_name"`
	TradeName                    *string           `json:"trade_name"`
	NIT                          string            `json:"nit"`
	DV                           *int              `json:"dv"`
	EconomicActivity             *string           `json:"economic_activity"`
	OrganizationType             string            `json:"organization_type" db:",default"`
	IsVatResponsible             bool              `json:"is_vat_responsible" db:",default"`
	RegistrationCode             *string           `json:"registration_code"`
	FiscalResponsibilities       db.JSON[[]string] `json:"fiscal_responsibilities" db:",default"`
	Address                      string            `json:"address"`
	Phone                        string            `json:"phone"`
	Email                        string            `json:"email"`
	MunicipalityID               uuid.UUID         `json:"municipality_id"`
	LogoURL                      *string           `json:"logo_url"`
	IsElectronicInvoicingEnabled bool              `json:"is_electronic_invoicing_enabled" db:",default"`
	CreatedAt                    time.Time         `json:"created_at"`
	UpdatedAt                    time.Time         `json:"updated_at"`

	Municipality *Municipality `json:"municipality,omitzero" model:"belongs_to"`
}

func (ClinicSetting) TableName() string {
	return "clinic_settings"
}
