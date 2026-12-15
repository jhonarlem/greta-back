package models

import (
	"time"
	"uuid"
)

type DocumentType string

const (
	DocumentCC  DocumentType = "CC"
	DocumentCE  DocumentType = "CE"
	DocumentTI  DocumentType = "TI"
	DocumentPPT DocumentType = "PPT"
	DocumentNIT DocumentType = "NIT"
)

// ThirdParty es la identidad fiscal de un propietario proveedor o empleado
// Los booleanos permiten que una misma persona tenga varios roles sin duplicar el documento
// UserID es opcional porque un tercero puede no tener acceso al portal
// ThirdParty es la identidad fiscal de un propietario proveedor o empleado
// Los booleanos permiten que una misma persona tenga varios roles sin duplicar el documento
// UserID es opcional porque un tercero puede no tener acceso al portal
// Los campos fiscales construyen el customer de Factus v2 y traen defaults practicos
type ThirdParty struct {
	ID                     uuid.UUID    `json:"id"`
	UserID                 *uuid.UUID   `json:"user_id"`
	IsOwner                bool         `json:"is_owner" db:",default"`
	IsSupplier             bool         `json:"is_supplier" db:",default"`
	IsEmployee             bool         `json:"is_employee" db:",default"`
	IsActive               bool         `json:"is_active" db:",default"`
	DocumentType           DocumentType `json:"document_type"`
	DocumentNumber         string       `json:"document_number"`
	DV                     *int         `json:"dv" db:"dv"`
	Company                *string      `json:"company"`
	Name                   string       `json:"name"`
	Email                  *string      `json:"email"`
	Cellphone              string       `json:"cellphone"`
	MunicipalityID         uuid.UUID    `json:"municipality_id"`
	Street                 string       `json:"street"`
	OrganizationType       string       `json:"organization_type" db:",default"`
	Tribute                string       `json:"tribute" db:",default"`
	FiscalResponsibilities string       `json:"fiscal_responsibilities" db:",default"`
	CreatedAt              time.Time    `json:"created_at"`
	UpdatedAt              time.Time    `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	Municipality *Municipality `json:"municipality,omitzero" model:"belongs_to"`
}

func (ThirdParty) TableName() string {
	return "third_parties"
}
