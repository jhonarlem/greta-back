package thirdparties

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/mensajes"
)

type IndexRequest struct {
	Role         string `json:"role"`
	DocumentType string `json:"document_type"`
	Active       *bool  `json:"active"`
	Search       string `json:"search"`
}

type StoreRequest struct {
	UserID                 *uuid.UUID          `json:"user_id"`
	IsOwner                bool                `json:"is_owner"`
	IsSupplier             bool                `json:"is_supplier"`
	IsEmployee             bool                `json:"is_employee"`
	DocumentType           models.DocumentType `json:"document_type"`
	DocumentNumber         string              `json:"document_number" transform:"uppercase"`
	DV                     *int                `json:"dv"`
	Company                *string             `json:"company" transform:"uppercase"`
	Name                   string              `json:"name" transform:"uppercase"`
	Email                  *string             `json:"email" transform:"lowercase"`
	Cellphone              string              `json:"cellphone"`
	MunicipalityID         uuid.UUID           `json:"municipality_id"`
	Street                 string              `json:"street" transform:"uppercase"`
	OrganizationType       *string             `json:"organization_type" transform:"uppercase"`
	Tribute                *string             `json:"tribute" transform:"uppercase"`
	FiscalResponsibilities *string             `json:"fiscal_responsibilities" transform:"uppercase"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID,
			model.Exists[models.User]().Message(mensajes.UsuarioNoExiste),
			model.Unique[models.ThirdParty]("user_id").Message(mensajes.UsuarioDuplicado),
		).Invalid(mensajes.UsuarioInvalido).Label("usuario"),
		rule.Field(&f.IsOwner).Invalid(mensajes.BooleanoInvalido).Label("propietario"),
		rule.Field(&f.IsSupplier).Invalid(mensajes.BooleanoInvalido).Label("proveedor"),
		rule.Field(&f.IsEmployee).Invalid(mensajes.BooleanoInvalido).Label("empleado"),
		rule.Field(&f.DocumentType,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.DocumentCC, models.DocumentCE, models.DocumentTI, models.DocumentPPT, models.DocumentNIT).Message(mensajes.DocumentoInvalido),
		).Label("tipo de documento"),
		rule.Field(&f.DocumentNumber,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.ThirdParty]().Message(mensajes.DocumentoDuplicado),
		).Label("documento"),
		rule.Field(&f.DV,
			rule.When(f.DocumentType == models.DocumentNIT,
				rule.Required.Message(mensajes.Requerido),
				rule.Min(0).Message(mensajes.DigitoInvalido),
				rule.Max(9).Message(mensajes.DigitoInvalido),
			),
			rule.When(f.DocumentType != models.DocumentNIT,
				rule.Prohibited.Message("El dígito de verificación solo aplica para NIT"),
			),
		).Invalid(mensajes.DigitoEntero).Label("dígito de verificación"),
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Email,
			rule.Email.Message(mensajes.EmailInvalido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("correo"),
		rule.Field(&f.Cellphone,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(30).Message(mensajes.Maximo),
		).Label("celular"),
		rule.Field(&f.MunicipalityID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Municipality]().Message(mensajes.MunicipioNoExiste),
		).Invalid(mensajes.MunicipioInvalido).Label("municipio"),
		rule.Field(&f.Street,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("dirección"),
		rule.Field(&f.Company,
			rule.Max(255).Message(mensajes.Maximo),
			rule.When(f.DocumentType == models.DocumentNIT,
				rule.Required.Message(mensajes.Requerido),
			),
			rule.When(f.DocumentType != models.DocumentNIT,
				rule.Prohibited.Message("La empresa solo aplica para NIT"),
			),
		).Label("empresa"),
		rule.Field(&f.OrganizationType, rule.Max(255).Message(mensajes.Maximo)).Label("tipo de organización"),
		rule.Field(&f.Tribute, rule.Max(255).Message(mensajes.Maximo)).Label("tributo"),
		rule.Field(&f.FiscalResponsibilities, rule.Max(255).Message(mensajes.Maximo)).Label("responsabilidades fiscales"),
	)
}

type UpdateRequest struct {
	UserID                 validation.Sometimes[*uuid.UUID]          `json:"user_id"`
	IsOwner                validation.Sometimes[bool]                `json:"is_owner"`
	IsSupplier             validation.Sometimes[bool]                `json:"is_supplier"`
	IsEmployee             validation.Sometimes[bool]                `json:"is_employee"`
	IsActive               validation.Sometimes[bool]                `json:"is_active"`
	DocumentType           validation.Sometimes[models.DocumentType] `json:"document_type"`
	DocumentNumber         validation.Sometimes[string]              `json:"document_number" transform:"uppercase"`
	DV                     validation.Sometimes[*int]                `json:"dv"`
	Company                validation.Sometimes[*string]             `json:"company" transform:"uppercase"`
	Name                   validation.Sometimes[string]              `json:"name" transform:"uppercase"`
	Email                  validation.Sometimes[*string]             `json:"email" transform:"lowercase"`
	Cellphone              validation.Sometimes[string]              `json:"cellphone"`
	MunicipalityID         validation.Sometimes[uuid.UUID]           `json:"municipality_id"`
	Street                 validation.Sometimes[string]              `json:"street" transform:"uppercase"`
	OrganizationType       validation.Sometimes[*string]             `json:"organization_type" transform:"uppercase"`
	Tribute                validation.Sometimes[*string]             `json:"tribute" transform:"uppercase"`
	FiscalResponsibilities validation.Sometimes[*string]             `json:"fiscal_responsibilities" transform:"uppercase"`

	party *models.ThirdParty
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID,
			model.Exists[models.User]().Message(mensajes.UsuarioNoExiste),
			model.Unique[models.ThirdParty]("user_id").Ignore(f.party).Message(mensajes.UsuarioDuplicado),
		).Invalid(mensajes.UsuarioInvalido).Label("usuario"),
		rule.Field(&f.IsOwner).Invalid(mensajes.BooleanoInvalido).Label("propietario"),
		rule.Field(&f.IsSupplier).Invalid(mensajes.BooleanoInvalido).Label("proveedor"),
		rule.Field(&f.IsEmployee).Invalid(mensajes.BooleanoInvalido).Label("empleado"),
		rule.Field(&f.IsActive).Invalid(mensajes.BooleanoInvalido).Label("activo"),
		rule.Field(&f.DocumentType,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.DocumentCC, models.DocumentCE, models.DocumentTI, models.DocumentPPT, models.DocumentNIT).Message(mensajes.DocumentoInvalido),
		).Label("tipo de documento"),
		rule.Field(&f.DocumentNumber,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.ThirdParty]().Ignore(f.party).Message(mensajes.DocumentoDuplicado),
		).Label("documento"),
		rule.Field(&f.DV,
			rule.Min(0).Message(mensajes.DigitoInvalido),
			rule.Max(9).Message(mensajes.DigitoInvalido),
		).Invalid(mensajes.DigitoEntero).Label("dígito de verificación"),
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Email,
			rule.Email.Message(mensajes.EmailInvalido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("correo"),
		rule.Field(&f.Cellphone,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(30).Message(mensajes.Maximo),
		).Label("celular"),
		rule.Field(&f.MunicipalityID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Municipality]().Message(mensajes.MunicipioNoExiste),
		).Invalid(mensajes.MunicipioInvalido).Label("municipio"),
		rule.Field(&f.Street,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("dirección"),
		rule.Field(&f.Company, rule.Max(255).Message(mensajes.Maximo)).Label("empresa"),
		rule.Field(&f.OrganizationType, rule.Max(255).Message(mensajes.Maximo)).Label("tipo de organización"),
		rule.Field(&f.Tribute, rule.Max(255).Message(mensajes.Maximo)).Label("tributo"),
		rule.Field(&f.FiscalResponsibilities, rule.Max(255).Message(mensajes.Maximo)).Label("responsabilidades fiscales"),
	)
}

type thirdPartyResponse struct {
	ID                     uuid.UUID           `json:"id"`
	UserID                 *uuid.UUID          `json:"user_id"`
	IsOwner                bool                `json:"is_owner"`
	IsSupplier             bool                `json:"is_supplier"`
	IsEmployee             bool                `json:"is_employee"`
	IsActive               bool                `json:"is_active"`
	DocumentType           models.DocumentType `json:"document_type"`
	DocumentNumber         string              `json:"document_number"`
	DV                     *int                `json:"dv"`
	Company                *string             `json:"company"`
	Name                   string              `json:"name"`
	Email                  *string             `json:"email"`
	Cellphone              string              `json:"cellphone"`
	MunicipalityID         uuid.UUID           `json:"municipality_id"`
	MunicipalityLabel      string              `json:"municipality_label"`
	Street                 string              `json:"street"`
	OrganizationType       string              `json:"organization_type"`
	Tribute                string              `json:"tribute"`
	FiscalResponsibilities string              `json:"fiscal_responsibilities"`
	CreatedAt              time.Time           `json:"created_at"`
	UpdatedAt              time.Time           `json:"updated_at"`
}

func toResponse(party models.ThirdParty) thirdPartyResponse {
	label := ""
	if party.Municipality != nil {
		label = party.Municipality.Name + " - " + party.Municipality.Department
	}

	return thirdPartyResponse{
		ID:                     party.ID,
		UserID:                 party.UserID,
		IsOwner:                party.IsOwner,
		IsSupplier:             party.IsSupplier,
		IsEmployee:             party.IsEmployee,
		IsActive:               party.IsActive,
		DocumentType:           party.DocumentType,
		DocumentNumber:         party.DocumentNumber,
		DV:                     party.DV,
		Company:                party.Company,
		Name:                   party.Name,
		Email:                  party.Email,
		Cellphone:              party.Cellphone,
		MunicipalityID:         party.MunicipalityID,
		MunicipalityLabel:      label,
		Street:                 party.Street,
		OrganizationType:       party.OrganizationType,
		Tribute:                party.Tribute,
		FiscalResponsibilities: party.FiscalResponsibilities,
		CreatedAt:              party.CreatedAt,
		UpdatedAt:              party.UpdatedAt,
	}
}

// Index lista terceros y permite filtrar por rol documento o busqueda
// El municipio se carga de una vez para no hacer una consulta por cada fila
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.ThirdParty]().With("municipality")

	switch filters.Role {
	case "":
	case "owner":
		query = query.WhereEq("is_owner", true)
	case "supplier":
		query = query.WhereEq("is_supplier", true)
	case "employee":
		query = query.WhereEq("is_employee", true)
	default:
		return web.Abortf(http.StatusUnprocessableEntity, "El rol debe ser propietario, proveedor o empleado")
	}

	if filters.DocumentType != "" {
		switch models.DocumentType(filters.DocumentType) {
		case models.DocumentCC, models.DocumentCE, models.DocumentTI, models.DocumentPPT, models.DocumentNIT:
			query = query.WhereEq("document_type", filters.DocumentType)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.DocumentoInvalido)
		}
	}

	if filters.Active != nil {
		query = query.WhereEq("is_active", *filters.Active)
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.ThirdParty]) *model.Builder[models.ThirdParty] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("company", pattern, false).
				OrWhereLike("document_number", pattern, false).
				OrWhereLike("email", pattern, false)
		})
	}

	page, err := query.
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(toResponse))
}

// Destroy desactiva un tercero sin borrarlo
// Se conserva porque puede tener mascotas compras o historial asociado
func Destroy(r *web.Request) *web.Response {
	party, err := model.FromRoute[models.ThirdParty](r, "thirdParty")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &party, db.Values{"is_active": false}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Show devuelve un tercero por el UUID de la ruta
// El municipio se carga con el tercero para devolver el label
func Show(r *web.Request) *web.Response {
	party, err := model.Query[models.ThirdParty]().
		With("municipality").
		FromRoute(r, "thirdParty")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(party)})
}

// Update cambia solo los campos que llegan en el PATCH
// Antes de guardar revisa que los roles y los datos de NIT sigan siendo validos
func Update(r *web.Request) *web.Response {
	party, err := model.FromRoute[models.ThirdParty](r, "thirdParty")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{party: &party}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	documentType := party.DocumentType
	if form.DocumentType.Present {
		documentType = form.DocumentType.Value
	}

	company := party.Company
	if form.Company.Present {
		company = form.Company.Value
	}
	dv := party.DV
	if form.DV.Present {
		dv = form.DV.Value
	}

	if documentType == models.DocumentNIT {
		if company == nil || strings.TrimSpace(*company) == "" {
			return web.Abortf(http.StatusUnprocessableEntity, "La empresa es obligatoria para NIT")
		}
		if dv == nil {
			return web.Abortf(http.StatusUnprocessableEntity, "El dígito de verificación es obligatorio para NIT")
		}
	} else {
		if company != nil && strings.TrimSpace(*company) != "" {
			return web.Abortf(http.StatusUnprocessableEntity, "La empresa solo aplica para NIT")
		}
		if dv != nil {
			return web.Abortf(http.StatusUnprocessableEntity, "El dígito de verificación solo aplica para NIT")
		}
	}

	isOwner := party.IsOwner
	if form.IsOwner.Present {
		isOwner = form.IsOwner.Value
	}
	isSupplier := party.IsSupplier
	if form.IsSupplier.Present {
		isSupplier = form.IsSupplier.Value
	}
	isEmployee := party.IsEmployee
	if form.IsEmployee.Present {
		isEmployee = form.IsEmployee.Value
	}
	if !isOwner && !isSupplier && !isEmployee {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.RolesRequeridos)
	}

	err = model.Update(r, &party, db.Values{
		"user_id":                 form.UserID,
		"is_owner":                form.IsOwner,
		"is_supplier":             form.IsSupplier,
		"is_employee":             form.IsEmployee,
		"is_active":               form.IsActive,
		"document_type":           form.DocumentType,
		"document_number":         form.DocumentNumber,
		"dv":                      form.DV,
		"company":                 form.Company,
		"name":                    form.Name,
		"email":                   form.Email,
		"cellphone":               form.Cellphone,
		"municipality_id":         form.MunicipalityID,
		"street":                  form.Street,
		"organization_type":       form.OrganizationType,
		"tribute":                 form.Tribute,
		"fiscal_responsibilities": form.FiscalResponsibilities,
	})
	if err != nil {
		return web.Fail(err)
	}

	updated, err := model.Query[models.ThirdParty]().
		With("municipality").
		WhereEq("id", party.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(updated)})
}

// Store crea un tercero con uno o varios roles
// El municipio se valida antes y despues se carga para devolver el label
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if !form.IsOwner && !form.IsSupplier && !form.IsEmployee {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.RolesRequeridos)
	}

	party := models.ThirdParty{
		UserID:                 form.UserID,
		IsOwner:                form.IsOwner,
		IsSupplier:             form.IsSupplier,
		IsEmployee:             form.IsEmployee,
		DocumentType:           form.DocumentType,
		DocumentNumber:         form.DocumentNumber,
		DV:                     form.DV,
		Company:                form.Company,
		Name:                   form.Name,
		Email:                  form.Email,
		Cellphone:              form.Cellphone,
		MunicipalityID:         form.MunicipalityID,
		Street:                 form.Street,
		OrganizationType:       stringFromPtr(form.OrganizationType),
		Tribute:                stringFromPtr(form.Tribute),
		FiscalResponsibilities: stringFromPtr(form.FiscalResponsibilities),
	}
	if err := model.Create(r, &party); err != nil {
		return web.Fail(err)
	}

	municipality, err := model.Find[models.Municipality](r, form.MunicipalityID)
	if err != nil {
		return web.Fail(err)
	}
	party.Municipality = &municipality

	return web.JSON(map[string]any{"data": toResponse(party)}).WithStatus(http.StatusCreated)
}

// stringFromPtr convierte el puntero opcional en cadena vacia
// Con cadena vacia el default de la base llena el campo fiscal
func stringFromPtr(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
