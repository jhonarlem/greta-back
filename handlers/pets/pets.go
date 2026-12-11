package pets

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
)

type IndexRequest struct {
	Search  string `json:"search"`
	Species string `json:"species"`
	Status  string `json:"status"`
	OwnerID string `json:"owner_id"`
}

type StoreRequest struct {
	OwnerID         validation.Sometimes[uuid.UUID] `json:"owner_id"`
	Name            string                          `json:"name" transform:"uppercase"`
	Species         models.Species                  `json:"species"`
	Breed           *string                         `json:"breed" transform:"uppercase"`
	Sex             models.Sex                      `json:"sex"`
	BirthDateApprox *date.Date                      `json:"birth_date_approx"`
	Color           *string                         `json:"color" transform:"uppercase"`
	Neutered        bool                            `json:"neutered"`
	MicrochipNumber *string                         `json:"microchip_number" transform:"uppercase"`
	CurrentWeightKg *numeric.Decimal                `json:"current_weight_kg"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OwnerID,
			model.Exists[models.ThirdParty]().
				Where("is_owner", true).
				Where("is_active", true).
				Message(mensajes.PropietarioNoExiste),
		).Invalid(mensajes.PropietarioInvalido).Label("propietario"),
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Species,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.SpeciesPerro, models.SpeciesGato, models.SpeciesAve, models.SpeciesConejo, models.SpeciesReptil, models.SpeciesOtro).Message(mensajes.EspecieInvalida),
		).Label("especie"),
		rule.Field(&f.Breed, rule.Max(255).Message(mensajes.Maximo)).Label("raza"),
		rule.Field(&f.Sex,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.SexMacho, models.SexHembra).Message(mensajes.SexoInvalido),
		).Label("sexo"),
		rule.Field(&f.BirthDateApprox, rule.Date.Message(mensajes.FechaInvalida)).Label("fecha de nacimiento"),
		rule.Field(&f.Color, rule.Max(255).Message(mensajes.Maximo)).Label("color"),
		rule.Field(&f.Neutered).Invalid(mensajes.BooleanoInvalido).Label("esterilizado"),
		rule.Field(&f.MicrochipNumber,
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.Pet]("microchip_number").Message(mensajes.MicrochipDuplicado),
		).Label("microchip"),
		rule.Field(&f.CurrentWeightKg,
			rule.DecimalBetween(0, 2).Message(mensajes.PesoDecimal),
			rule.Min(0.1).Message(mensajes.PesoMinimo),
			rule.Max(200).Message(mensajes.PesoMaximo),
		).Label("peso"),
	)
}

type UpdateRequest struct {
	OwnerID         validation.Sometimes[uuid.UUID]        `json:"owner_id"`
	Name            validation.Sometimes[string]           `json:"name" transform:"uppercase"`
	Species         validation.Sometimes[models.Species]   `json:"species"`
	Breed           validation.Sometimes[*string]          `json:"breed" transform:"uppercase"`
	Sex             validation.Sometimes[models.Sex]       `json:"sex"`
	BirthDateApprox validation.Sometimes[*date.Date]       `json:"birth_date_approx"`
	Color           validation.Sometimes[*string]          `json:"color" transform:"uppercase"`
	Neutered        validation.Sometimes[bool]             `json:"neutered"`
	MicrochipNumber validation.Sometimes[*string]          `json:"microchip_number" transform:"uppercase"`
	CurrentWeightKg validation.Sometimes[*numeric.Decimal] `json:"current_weight_kg"`
	Status          validation.Sometimes[models.PetStatus] `json:"status"`

	pet *models.Pet
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OwnerID,
			model.Exists[models.ThirdParty]().
				Where("is_owner", true).
				Where("is_active", true).
				Message(mensajes.PropietarioNoExiste),
		).Invalid(mensajes.PropietarioInvalido).Label("propietario"),
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Species,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.SpeciesPerro, models.SpeciesGato, models.SpeciesAve, models.SpeciesConejo, models.SpeciesReptil, models.SpeciesOtro).Message(mensajes.EspecieInvalida),
		).Label("especie"),
		rule.Field(&f.Breed, rule.Max(255).Message(mensajes.Maximo)).Label("raza"),
		rule.Field(&f.Sex,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.SexMacho, models.SexHembra).Message(mensajes.SexoInvalido),
		).Label("sexo"),
		rule.Field(&f.BirthDateApprox, rule.Date.Message(mensajes.FechaInvalida)).Label("fecha de nacimiento"),
		rule.Field(&f.Color, rule.Max(255).Message(mensajes.Maximo)).Label("color"),
		rule.Field(&f.Neutered).Invalid(mensajes.BooleanoInvalido).Label("esterilizado"),
		rule.Field(&f.MicrochipNumber,
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.Pet]("microchip_number").Ignore(f.pet).Message(mensajes.MicrochipDuplicado),
		).Label("microchip"),
		rule.Field(&f.CurrentWeightKg,
			rule.DecimalBetween(0, 2).Message(mensajes.PesoDecimal),
			rule.Min(0.1).Message(mensajes.PesoMinimo),
			rule.Max(200).Message(mensajes.PesoMaximo),
		).Label("peso"),
		rule.Field(&f.Status,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.PetStatusActiva, models.PetStatusInactiva, models.PetStatusFallecida).Message(mensajes.EstadoMascotaInvalido),
		).Label("estado"),
	)
}

type petResponse struct {
	ID              uuid.UUID        `json:"id"`
	OwnerID         uuid.UUID        `json:"owner_id"`
	OwnerName       string           `json:"owner_name"`
	OwnerDocument   string           `json:"owner_document_number"`
	Name            string           `json:"name"`
	Species         models.Species   `json:"species"`
	Breed           *string          `json:"breed"`
	Sex             models.Sex       `json:"sex"`
	BirthDateApprox *date.Date       `json:"birth_date_approx"`
	Color           *string          `json:"color"`
	Neutered        bool             `json:"neutered"`
	MicrochipNumber *string          `json:"microchip_number"`
	CurrentWeightKg *numeric.Decimal `json:"current_weight_kg"`
	Status          models.PetStatus `json:"status"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func toResponse(pet models.Pet) petResponse {
	ownerName := ""
	ownerDocument := ""
	if pet.Owner != nil {
		ownerName = pet.Owner.Name
		ownerDocument = pet.Owner.DocumentNumber
	}

	return petResponse{
		ID:              pet.ID,
		OwnerID:         pet.OwnerID,
		OwnerName:       ownerName,
		OwnerDocument:   ownerDocument,
		Name:            pet.Name,
		Species:         pet.Species,
		Breed:           pet.Breed,
		Sex:             pet.Sex,
		BirthDateApprox: pet.BirthDateApprox,
		Color:           pet.Color,
		Neutered:        pet.Neutered,
		MicrochipNumber: pet.MicrochipNumber,
		CurrentWeightKg: pet.CurrentWeightKg,
		Status:          pet.Status,
		CreatedAt:       pet.CreatedAt,
		UpdatedAt:       pet.UpdatedAt,
	}
}

// Index lista mascotas y las acota segun el rol
// El propietario solo ve las de su tercero y el veterinario o admin ven todas
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Query[models.Pet]().With("owner")

	if user.IsPropietario() {
		owner, err := actions.OwnerForUser(r, user)
		if err != nil {
			return web.Fail(err)
		}
		if owner == nil {
			return web.Abortf(http.StatusForbidden, mensajes.PropietarioNoVinculado)
		}
		query = query.WhereEq("owner_id", owner.ID)
	} else if filters.OwnerID != "" {
		ownerID, err := uuid.Parse(filters.OwnerID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.PropietarioInvalido)
		}
		query = query.WhereEq("owner_id", ownerID)
	}

	if filters.Species != "" {
		switch models.Species(filters.Species) {
		case models.SpeciesPerro, models.SpeciesGato, models.SpeciesAve, models.SpeciesConejo, models.SpeciesReptil, models.SpeciesOtro:
			query = query.WhereEq("species", filters.Species)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.EspecieInvalida)
		}
	}

	if filters.Status != "" {
		switch models.PetStatus(filters.Status) {
		case models.PetStatusActiva, models.PetStatusInactiva, models.PetStatusFallecida:
			query = query.WhereEq("status", filters.Status)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.EstadoMascotaInvalido)
		}
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Pet]) *model.Builder[models.Pet] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("breed", pattern, false).
				OrWhereLike("microchip_number", pattern, false)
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

// Show devuelve una mascota por UUID
// El propietario solo entra a las suyas y los demas reciben 404
func Show(r *web.Request) *web.Response {
	pet, err := model.Query[models.Pet]().
		With("owner").
		FromRoute(r, "pet")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPet(&pet)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(pet)})
}

// Store crea una mascota a nombre de un propietario activo
// Si el que crea es propietario se usa su tercero y no el owner_id que mande el cliente
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	ownerID, fail := resolveOwner(r, user, form.OwnerID)
	if fail != nil {
		return fail
	}

	if err := auth.Authorize(r, policies.CreatePet()); err != nil {
		return web.Fail(err)
	}
	if fail := validateBirthDate(r, form.BirthDateApprox); fail != nil {
		return fail
	}

	pet := models.Pet{
		OwnerID:         ownerID,
		Name:            form.Name,
		Species:         form.Species,
		Breed:           form.Breed,
		Sex:             form.Sex,
		BirthDateApprox: form.BirthDateApprox,
		Color:           form.Color,
		Neutered:        form.Neutered,
		MicrochipNumber: form.MicrochipNumber,
		CurrentWeightKg: form.CurrentWeightKg,
	}
	if err := model.Create(r, &pet); err != nil {
		return web.Fail(err)
	}

	owner, err := model.Find[models.ThirdParty](r, ownerID)
	if err != nil {
		return web.Fail(err)
	}
	pet.Owner = &owner

	return web.JSON(map[string]any{"data": toResponse(pet)}).WithStatus(http.StatusCreated)
}

// Update cambia solo los campos que llegan en el PATCH
// El dueño de la mascota solo lo puede cambiar el admin
func Update(r *web.Request) *web.Response {
	pet, err := model.Query[models.Pet]().
		With("owner").
		FromRoute(r, "pet")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePet(&pet)); err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{pet: &pet}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if form.OwnerID.Present && !models.CurrentUser(r).IsAdmin() {
		return web.Abortf(http.StatusForbidden, mensajes.PropietarioSoloAdmin)
	}

	birthDate := pet.BirthDateApprox
	if form.BirthDateApprox.Present {
		birthDate = form.BirthDateApprox.Value
	}
	if fail := validateBirthDate(r, birthDate); fail != nil {
		return fail
	}

	err = model.Update(r, &pet, db.Values{
		"owner_id":          form.OwnerID,
		"name":              form.Name,
		"species":           form.Species,
		"breed":             form.Breed,
		"sex":               form.Sex,
		"birth_date_approx": form.BirthDateApprox,
		"color":             form.Color,
		"neutered":          form.Neutered,
		"microchip_number":  form.MicrochipNumber,
		"current_weight_kg": form.CurrentWeightKg,
		"status":            form.Status,
	})
	if err != nil {
		return web.Fail(err)
	}

	updated, err := model.Query[models.Pet]().
		With("owner").
		WhereEq("id", pet.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(updated)})
}

// Destroy da de baja la mascota sin borrarla
// Se conserva porque puede tener citas consultas o vacunas asociadas
func Destroy(r *web.Request) *web.Response {
	pet, err := model.FromRoute[models.Pet](r, "pet")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeletePet(&pet)); err != nil {
		return web.Fail(err)
	}

	// Una mascota fallecida se conserva como fallecida y no se vuelve inactiva
	if pet.Status == models.PetStatusFallecida {
		return web.Abortf(http.StatusConflict, mensajes.MascotaFallecida)
	}

	if err := model.Update(r, &pet, db.Values{"status": models.PetStatusInactiva}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// resolveOwner decide a nombre de quien queda la mascota
// El propietario usa su propio tercero y el admin o veterinario deben mandar owner_id
func resolveOwner(r *web.Request, user *models.User, sent validation.Sometimes[uuid.UUID]) (uuid.UUID, *web.Response) {
	if user.IsPropietario() {
		owner, err := actions.OwnerForUser(r, user)
		if err != nil {
			return uuid.Nil(), web.Fail(err)
		}
		if owner == nil {
			return uuid.Nil(), web.Abortf(http.StatusForbidden, mensajes.PropietarioNoVinculado)
		}
		if sent.Present && sent.Value != owner.ID {
			return uuid.Nil(), web.Abortf(http.StatusForbidden, "No puedes crear mascotas para otro propietario")
		}

		return owner.ID, nil
	}

	if !sent.Present {
		return uuid.Nil(), web.Abortf(http.StatusUnprocessableEntity, mensajes.PropietarioRequerido)
	}

	return sent.Value, nil
}

// validateBirthDate revisa que la fecha no quede en el futuro
func validateBirthDate(r *web.Request, birthDate *date.Date) *web.Response {
	if birthDate == nil {
		return nil
	}
	if birthDate.After(date.TodayIn(r, services.From(r).Location)) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaFutura)
	}

	return nil
}
