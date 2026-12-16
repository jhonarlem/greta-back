package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// ClinicSetting crea la configuracion singleton para las pruebas de ventas
// Con la facturacion electronica apagada las ventas quedan en el POS
var ClinicSetting = factory.New(func(fake *factory.Faker) models.ClinicSetting {
	return models.ClinicSetting{
		BusinessName:                 "VETERINARIA DE PRUEBA",
		NIT:                          "900000000",
		OrganizationType:             models.OrganizationPersonaJuridica,
		IsVatResponsible:             true,
		FiscalResponsibilities:       db.NewJSON([]string{models.FiscalResponsibilityNoResponsable}),
		Address:                      "CALLE 1 # 2-3",
		Phone:                        "6010000000",
		Email:                        "pruebas@greta.com",
		IsElectronicInvoicingEnabled: false,
	}
}).For("municipality", Municipality)

// ElectronicClinicSetting enciende la facturacion electronica para probar Factus
func ElectronicClinicSetting(_ *factory.Faker, settings *models.ClinicSetting) {
	settings.IsElectronicInvoicingEnabled = true
}

// NotVatResponsible deja la clinica como no responsable de IVA
func NotVatResponsible(_ *factory.Faker, settings *models.ClinicSetting) {
	settings.IsVatResponsible = false
}
