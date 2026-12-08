package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type seedThirdParty struct {
	IsOwner                bool
	IsSupplier             bool
	IsEmployee             bool
	DocumentType           models.DocumentType
	DocumentNumber         string
	DV                     *int
	Company                *string
	Name                   string
	Email                  *string
	Cellphone              string
	Street                 string
	OrganizationType       *string
	Tribute                *string
	FiscalResponsibilities *string
}

// thirdParties deja tres terceros de ejemplo: propietario proveedor y empleado
// Se puede correr varias veces porque busca por numero de documento
func thirdParties(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "municipalities"); err != nil {
		return err
	}

	municipality, err := model.Query[models.Municipality]().
		WhereEq("code", "41001").
		First(ctx)
	if err != nil {
		return err
	}

	nitCompany := "DISTRIBUIDORA SUR SAS"
	nitEmail := "compras@distribuidorasur.com"
	nitOrganization := "PERSONA JURIDICA"
	nitTribute := "RESPONSABLE DE IVA"
	nitFiscal := "RESPONSABLE DE IVA"
	dv := 5

	juanEmail := "juan.perez@example.com"
	juanOrganization := "PERSONA NATURAL"
	juanTribute := "NO RESPONSABLE"
	juanFiscal := "NINGUNA"

	mariaEmail := "maria.gomez@example.com"
	mariaOrganization := "PERSONA NATURAL"
	mariaTribute := "NO RESPONSABLE"
	mariaFiscal := "NINGUNA"

	seed := []seedThirdParty{
		{
			IsOwner:                true,
			DocumentType:           models.DocumentCC,
			DocumentNumber:         "1020304050",
			Name:                   "JUAN PEREZ",
			Email:                  &juanEmail,
			Cellphone:              "3001234567",
			Street:                 "CALLE 10 # 5-20",
			OrganizationType:       &juanOrganization,
			Tribute:                &juanTribute,
			FiscalResponsibilities: &juanFiscal,
		},
		{
			IsSupplier:             true,
			DocumentType:           models.DocumentNIT,
			DocumentNumber:         "900123456",
			DV:                     &dv,
			Company:                &nitCompany,
			Name:                   "DISTRIBUIDORA SUR",
			Email:                  &nitEmail,
			Cellphone:              "6011234567",
			Street:                 "CARRERA 45 # 12-30",
			OrganizationType:       &nitOrganization,
			Tribute:                &nitTribute,
			FiscalResponsibilities: &nitFiscal,
		},
		{
			IsEmployee:             true,
			DocumentType:           models.DocumentCC,
			DocumentNumber:         "1020304051",
			Name:                   "MARIA GOMEZ",
			Email:                  &mariaEmail,
			Cellphone:              "3009876543",
			Street:                 "CARRERA 8 # 3-15",
			OrganizationType:       &mariaOrganization,
			Tribute:                &mariaTribute,
			FiscalResponsibilities: &mariaFiscal,
		},
	}

	for _, item := range seed {
		_, _, err := model.FirstOrCreate[models.ThirdParty](ctx, db.Values{
			"document_number": item.DocumentNumber,
		}, db.Values{
			"is_owner":                item.IsOwner,
			"is_supplier":             item.IsSupplier,
			"is_employee":             item.IsEmployee,
			"is_active":               true,
			"document_type":           item.DocumentType,
			"dv":                      item.DV,
			"company":                 item.Company,
			"name":                    item.Name,
			"email":                   item.Email,
			"cellphone":               item.Cellphone,
			"municipality_id":         municipality.ID,
			"street":                  item.Street,
			"organization_type":       item.OrganizationType,
			"tribute":                 item.Tribute,
			"fiscal_responsibilities": item.FiscalResponsibilities,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
