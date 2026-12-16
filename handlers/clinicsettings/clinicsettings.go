package clinicsettings

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/actions"
	"app/models"
	"app/support/mensajes"
)

type UpdateRequest struct {
	BusinessName                 validation.Sometimes[string]    `json:"business_name" transform:"uppercase"`
	TradeName                    validation.Sometimes[*string]   `json:"trade_name" transform:"uppercase"`
	NIT                          validation.Sometimes[string]    `json:"nit" transform:"uppercase"`
	DV                           validation.Sometimes[*int]      `json:"dv"`
	EconomicActivity             validation.Sometimes[*string]   `json:"economic_activity" transform:"uppercase"`
	OrganizationType             validation.Sometimes[string]    `json:"organization_type" transform:"uppercase"`
	IsVatResponsible             validation.Sometimes[bool]      `json:"is_vat_responsible"`
	RegistrationCode             validation.Sometimes[*string]   `json:"registration_code" transform:"uppercase"`
	FiscalResponsibilities       validation.Sometimes[[]string]  `json:"fiscal_responsibilities" transform:"uppercase"`
	Address                      validation.Sometimes[string]    `json:"address" transform:"uppercase"`
	Phone                        validation.Sometimes[string]    `json:"phone"`
	Email                        validation.Sometimes[string]    `json:"email" transform:"lowercase"`
	MunicipalityID               validation.Sometimes[uuid.UUID] `json:"municipality_id"`
	LogoURL                      validation.Sometimes[*string]   `json:"logo_url"`
	IsElectronicInvoicingEnabled validation.Sometimes[bool]      `json:"is_electronic_invoicing_enabled"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessName,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("razón social"),
		rule.Field(&f.TradeName, rule.Max(255).Message(mensajes.Maximo)).Label("nombre comercial"),
		rule.Field(&f.NIT,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(30).Message(mensajes.Maximo),
		).Label("NIT"),
		rule.Field(&f.DV,
			rule.Min(0).Message(mensajes.DigitoInvalido),
			rule.Max(9).Message(mensajes.DigitoInvalido),
		).Invalid(mensajes.DigitoEntero).Label("dígito de verificación"),
		rule.Field(&f.EconomicActivity, rule.Max(255).Message(mensajes.Maximo)).Label("actividad económica"),
		rule.Field(&f.OrganizationType,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.OrganizationPersonaNatural, models.OrganizationPersonaJuridica).Message(mensajes.TipoOrganizacionInvalida),
		).Label("tipo de organización"),
		rule.Field(&f.IsVatResponsible).Invalid(mensajes.BooleanoInvalido).Label("responsable de IVA"),
		rule.Field(&f.RegistrationCode, rule.Max(255).Message(mensajes.Maximo)).Label("matrícula mercantil"),
		rule.Field(&f.FiscalResponsibilities,
			rule.Required.Message(mensajes.ResponsabilidadFiscalRequerida),
			rule.Min(1).Message(mensajes.ResponsabilidadFiscalRequerida),
			rule.In(
				models.FiscalResponsibilityGranContribuyente,
				models.FiscalResponsibilityAutorretenedor,
				models.FiscalResponsibilityAgenteRetencionIVA,
				models.FiscalResponsibilityRegimenSimple,
				models.FiscalResponsibilityNoResponsable,
			).Message(mensajes.ResponsabilidadFiscalInvalida),
		).Label("responsabilidades fiscales"),
		rule.Field(&f.Address,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("dirección"),
		rule.Field(&f.Phone,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(30).Message(mensajes.Maximo),
		).Label("teléfono"),
		rule.Field(&f.Email,
			rule.Required.Message(mensajes.Requerido),
			rule.Email.Message(mensajes.EmailInvalido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("correo"),
		rule.Field(&f.MunicipalityID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Municipality]().Message(mensajes.MunicipioNoExiste),
		).Invalid(mensajes.MunicipioInvalido).Label("municipio"),
		rule.Field(&f.IsElectronicInvoicingEnabled).Invalid(mensajes.BooleanoInvalido).Label("facturación electrónica"),
	)
}

type clinicSettingsResponse struct {
	BusinessName                 string    `json:"business_name"`
	TradeName                    *string   `json:"trade_name"`
	NIT                          string    `json:"nit"`
	DV                           *int      `json:"dv"`
	EconomicActivity             *string   `json:"economic_activity"`
	OrganizationType             string    `json:"organization_type"`
	IsVatResponsible             bool      `json:"is_vat_responsible"`
	RegistrationCode             *string   `json:"registration_code"`
	FiscalResponsibilities       []string  `json:"fiscal_responsibilities"`
	Address                      string    `json:"address"`
	Phone                        string    `json:"phone"`
	Email                        string    `json:"email"`
	MunicipalityID               uuid.UUID `json:"municipality_id"`
	MunicipalityLabel            string    `json:"municipality_label"`
	LogoURL                      *string   `json:"logo_url"`
	IsElectronicInvoicingEnabled bool      `json:"is_electronic_invoicing_enabled"`
}

func toResponse(settings models.ClinicSetting) clinicSettingsResponse {
	label := ""
	if settings.Municipality != nil {
		label = settings.Municipality.Name + " - " + settings.Municipality.Department
	}

	responsibilities := settings.FiscalResponsibilities.V
	if responsibilities == nil {
		responsibilities = []string{}
	}

	return clinicSettingsResponse{
		BusinessName:                 settings.BusinessName,
		TradeName:                    settings.TradeName,
		NIT:                          settings.NIT,
		DV:                           settings.DV,
		EconomicActivity:             settings.EconomicActivity,
		OrganizationType:             settings.OrganizationType,
		IsVatResponsible:             settings.IsVatResponsible,
		RegistrationCode:             settings.RegistrationCode,
		FiscalResponsibilities:       responsibilities,
		Address:                      settings.Address,
		Phone:                        settings.Phone,
		Email:                        settings.Email,
		MunicipalityID:               settings.MunicipalityID,
		MunicipalityLabel:            label,
		LogoURL:                      settings.LogoURL,
		IsElectronicInvoicingEnabled: settings.IsElectronicInvoicingEnabled,
	}
}

// Show devuelve la configuracion de la veterinaria
func Show(r *web.Request) *web.Response {
	settings, err := actions.ClinicSettingsFor(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(settings)})
}

// Update cambia solo los campos que llegan en el PATCH
func Update(r *web.Request) *web.Response {
	settings, err := actions.ClinicSettingsFor(r)
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"business_name":                   form.BusinessName,
		"trade_name":                      form.TradeName,
		"nit":                             form.NIT,
		"dv":                              form.DV,
		"economic_activity":               form.EconomicActivity,
		"organization_type":               form.OrganizationType,
		"is_vat_responsible":              form.IsVatResponsible,
		"registration_code":               form.RegistrationCode,
		"address":                         form.Address,
		"phone":                           form.Phone,
		"email":                           form.Email,
		"municipality_id":                 form.MunicipalityID,
		"logo_url":                        form.LogoURL,
		"is_electronic_invoicing_enabled": form.IsElectronicInvoicingEnabled,
	}
	if form.FiscalResponsibilities.Present {
		values["fiscal_responsibilities"] = db.NewJSON(form.FiscalResponsibilities.Value)
	}
	if err := model.Update(r, &settings, values); err != nil {
		return web.Fail(err)
	}

	updated, err := actions.ClinicSettingsFor(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(updated)})
}
