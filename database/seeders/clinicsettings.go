package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// settings deja la configuracion singleton de la veterinaria
// La facturacion electronica queda habilitada para probar el modo hibrido en local
func settings(ctx context.Context) error {
	exists, err := model.Query[models.ClinicSetting]().Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	if err := laravel.CallSeeder(ctx, "municipalities"); err != nil {
		return err
	}

	municipality, err := model.Query[models.Municipality]().
		WhereEq("code", "41001").
		First(ctx)
	if err != nil {
		return err
	}

	tradeName := "GRETA"
	dv := 5
	economicActivity := "ACTIVIDADES VETERINARIAS"
	electronicEnabled := true

	setting := models.ClinicSetting{
		BusinessName:                 "VETERINARIA GRETA",
		TradeName:                    &tradeName,
		NIT:                          "900123456",
		DV:                           &dv,
		EconomicActivity:             &economicActivity,
		OrganizationType:             models.OrganizationPersonaJuridica,
		IsVatResponsible:             true,
		FiscalResponsibilities:       db.NewJSON([]string{models.FiscalResponsibilityNoResponsable}),
		Address:                      "CALLE 10 # 5-20",
		Phone:                        "6011234567",
		Email:                        "contacto@greta.com",
		MunicipalityID:               municipality.ID,
		IsElectronicInvoicingEnabled: electronicEnabled,
	}
	if err := model.Create(ctx, &setting); err != nil {
		return err
	}

	return nil
}
