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
	Address                      validation.Sometimes[string]    `json:"address" transform:"uppercase"`
	Phone                        validation.Sometimes[string]    `json:"phone"`
	Email                        validation.Sometimes[string]    `json:"email" transform:"lowercase"`
	MunicipalityID               validation.Sometimes[uuid.UUID] `json:"municipality_id"`
	LogoURL                      validation.Sometimes[*string]   `json:"logo_url"`
	IsElectronicInvoicingEnabled validation.Sometimes[bool]      `json:"is_electronic_invoicing_enabled"`
	FactusNumberingRangeID       validation.Sometimes[*int]      `json:"factus_numbering_range_id"`
	FactusCreditNoteRangeID      validation.Sometimes[*int]      `json:"factus_credit_note_range_id"`
	PosPrefix                    validation.Sometimes[string]    `json:"pos_prefix" transform:"uppercase"`
	ElectronicPrefix             validation.Sometimes[string]    `json:"electronic_prefix" transform:"uppercase"`
	ReturnPrefix                 validation.Sometimes[string]    `json:"return_prefix" transform:"uppercase"`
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
		rule.Field(&f.FactusNumberingRangeID, rule.Min(1).Message(mensajes.RangoFactusInvalido)).Label("rango de numeración"),
		rule.Field(&f.FactusCreditNoteRangeID, rule.Min(1).Message(mensajes.RangoFactusInvalido)).Label("rango de notas crédito"),
		rule.Field(&f.PosPrefix,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(10).Message(mensajes.Maximo),
		).Label("prefijo POS"),
		rule.Field(&f.ElectronicPrefix,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(10).Message(mensajes.Maximo),
		).Label("prefijo electrónico"),
		rule.Field(&f.ReturnPrefix,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(10).Message(mensajes.Maximo),
		).Label("prefijo de devoluciones"),
	)
}

type clinicSettingsResponse struct {
	BusinessName                 string    `json:"business_name"`
	TradeName                    *string   `json:"trade_name"`
	NIT                          string    `json:"nit"`
	DV                           *int      `json:"dv"`
	EconomicActivity             *string   `json:"economic_activity"`
	Address                      string    `json:"address"`
	Phone                        string    `json:"phone"`
	Email                        string    `json:"email"`
	MunicipalityID               uuid.UUID `json:"municipality_id"`
	MunicipalityLabel            string    `json:"municipality_label"`
	LogoURL                      *string   `json:"logo_url"`
	IsElectronicInvoicingEnabled bool      `json:"is_electronic_invoicing_enabled"`
	FactusNumberingRangeID       *int      `json:"factus_numbering_range_id"`
	FactusCreditNoteRangeID      *int      `json:"factus_credit_note_range_id"`
	PosPrefix                    string    `json:"pos_prefix"`
	ElectronicPrefix             string    `json:"electronic_prefix"`
	ReturnPrefix                 string    `json:"return_prefix"`
}

func toResponse(settings models.ClinicSetting) clinicSettingsResponse {
	label := ""
	if settings.Municipality != nil {
		label = settings.Municipality.Name + " - " + settings.Municipality.Department
	}

	return clinicSettingsResponse{
		BusinessName:                 settings.BusinessName,
		TradeName:                    settings.TradeName,
		NIT:                          settings.NIT,
		DV:                           settings.DV,
		EconomicActivity:             settings.EconomicActivity,
		Address:                      settings.Address,
		Phone:                        settings.Phone,
		Email:                        settings.Email,
		MunicipalityID:               settings.MunicipalityID,
		MunicipalityLabel:            label,
		LogoURL:                      settings.LogoURL,
		IsElectronicInvoicingEnabled: settings.IsElectronicInvoicingEnabled,
		FactusNumberingRangeID:       settings.FactusNumberingRangeID,
		FactusCreditNoteRangeID:      settings.FactusCreditNoteRangeID,
		PosPrefix:                    settings.PosPrefix,
		ElectronicPrefix:             settings.ElectronicPrefix,
		ReturnPrefix:                 settings.ReturnPrefix,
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

	if err := model.Update(r, &settings, db.Values{
		"business_name":                   form.BusinessName,
		"trade_name":                      form.TradeName,
		"nit":                             form.NIT,
		"dv":                              form.DV,
		"economic_activity":               form.EconomicActivity,
		"address":                         form.Address,
		"phone":                           form.Phone,
		"email":                           form.Email,
		"municipality_id":                 form.MunicipalityID,
		"logo_url":                        form.LogoURL,
		"is_electronic_invoicing_enabled": form.IsElectronicInvoicingEnabled,
		"factus_numbering_range_id":       form.FactusNumberingRangeID,
		"factus_credit_note_range_id":     form.FactusCreditNoteRangeID,
		"pos_prefix":                      form.PosPrefix,
		"electronic_prefix":               form.ElectronicPrefix,
		"return_prefix":                   form.ReturnPrefix,
	}); err != nil {
		return web.Fail(err)
	}

	updated, err := actions.ClinicSettingsFor(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(updated)})
}
