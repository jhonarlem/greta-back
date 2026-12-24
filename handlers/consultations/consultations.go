package consultations

import (
	"context"
	"errors"
	"net/http"
	"sort"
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
	"app/support/money"
)

var (
	errAppointmentPet    = errors.New("appointment pet mismatch")
	errAppointmentVet    = errors.New("appointment vet mismatch")
	errAppointmentClosed = errors.New("appointment closed")
	errProductInactive   = errors.New("product inactive")
)

type insufficientStockError struct {
	ProductName string
}

func (e insufficientStockError) Error() string {
	return "insufficient stock: " + e.ProductName
}

type IndexRequest struct {
	PetID          string `json:"pet_id"`
	VeterinarianID string `json:"veterinarian_id"`
	From           string `json:"from"`
	To             string `json:"to"`
}

type ConsultationProductRequest struct {
	ProductID           uuid.UUID       `json:"product_id"`
	Quantity            numeric.Decimal `json:"quantity"`
	AdministrationRoute *string         `json:"administration_route" transform:"uppercase"`
}

func (f *ConsultationProductRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Product]().
				Where("is_active", true).
				Message(mensajes.ProductoInactivo),
		).Invalid(mensajes.ProductoInvalido).Label("producto"),
		rule.Field(&f.Quantity,
			rule.DecimalBetween(0, 2).Message(mensajes.CantidadDecimales),
			rule.Min(0.01).Message(mensajes.CantidadInvalida),
		).Invalid(mensajes.CantidadNumero).Label("cantidad"),
		rule.Field(&f.AdministrationRoute, rule.Max(255).Message(mensajes.Maximo)).Label("vía de administración"),
	)
}

type PreventiveTreatmentRequest struct {
	Type              models.PreventiveTreatmentType `json:"type"`
	ProductID         *uuid.UUID                     `json:"product_id"`
	BiologicalName    *string                        `json:"biological_name" transform:"uppercase"`
	Laboratory        *string                        `json:"laboratory" transform:"uppercase"`
	Lot               *string                        `json:"lot" transform:"uppercase"`
	ApplicationDate   *date.Date                     `json:"application_date"`
	LotExpirationDate *date.Date                     `json:"lot_expiration_date"`
	NextDoseDate      *date.Date                     `json:"next_dose_date"`
	AdministeredDose  *string                        `json:"administered_dose" transform:"uppercase"`
	Notes             *string                        `json:"notes" transform:"uppercase"`
}

func (f *PreventiveTreatmentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.PreventiveTreatmentVacuna,
				models.PreventiveTreatmentDesparasitacion,
				models.PreventiveTreatmentOtro,
			).Message(mensajes.TipoTratamientoInvalido),
		).Invalid(mensajes.TipoTratamientoInvalido).Label("tipo"),
		rule.Field(&f.ProductID,
			model.Exists[models.Product]().
				Where("is_active", true).
				Message(mensajes.ProductoInactivo),
		).Invalid(mensajes.ProductoInvalido).Label("producto"),
		rule.Field(&f.BiologicalName,
			rule.When(f.ProductID == nil,
				rule.Required.Message(mensajes.Requerido),
			),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre del biológico"),
		rule.Field(&f.Laboratory,
			rule.When(f.Type == models.PreventiveTreatmentVacuna,
				rule.Required.Message(mensajes.VacunaLaboratorioRequerido),
			),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("laboratorio"),
		rule.Field(&f.Lot,
			rule.When(f.Type == models.PreventiveTreatmentVacuna,
				rule.Required.Message(mensajes.VacunaLoteRequerido),
			),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("lote"),
	)
}

type StoreRequest struct {
	AppointmentID        *uuid.UUID                   `json:"appointment_id"`
	PetID                uuid.UUID                    `json:"pet_id"`
	VeterinarianID       *uuid.UUID                   `json:"veterinarian_id"`
	ConsultedAt          *time.Time                   `json:"consulted_at"`
	WeightKg             *numeric.Decimal             `json:"weight_kg"`
	TemperatureC         *numeric.Decimal             `json:"temperature_c"`
	HeartRate            *int                         `json:"heart_rate"`
	RespiratoryRate      *int                         `json:"respiratory_rate"`
	Reason               string                       `json:"reason" transform:"uppercase"`
	Symptoms             *string                      `json:"symptoms" transform:"uppercase"`
	Diagnosis            string                       `json:"diagnosis" transform:"uppercase"`
	Treatment            *string                      `json:"treatment" transform:"uppercase"`
	Observations         *string                      `json:"observations" transform:"uppercase"`
	Products             []ConsultationProductRequest `json:"products"`
	PreventiveTreatments []PreventiveTreatmentRequest `json:"preventive_treatments"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AppointmentID,
			model.Exists[models.Appointment]().Message(mensajes.CitaNoExiste),
		).Invalid(mensajes.CitaNoExiste).Label("cita"),
		rule.Field(&f.PetID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Pet]().Message(mensajes.MascotaNoExiste),
		).Invalid(mensajes.MascotaInvalida).Label("mascota"),
		rule.Field(&f.VeterinarianID,
			model.Exists[models.Veterinarian]().
				Where("is_active", true).
				Message(mensajes.VeterinarioNoActivo),
		).Invalid(mensajes.VeterinarioInvalido).Label("veterinario"),
		rule.Field(&f.ConsultedAt, rule.DateTime.Message(mensajes.FechaInicioInvalida)).Label("fecha de consulta"),
		rule.Field(&f.WeightKg,
			rule.DecimalBetween(0, 2).Message(mensajes.StockDecimales),
			rule.Min(0.01).Message(mensajes.PesoPositivo),
		).Invalid(mensajes.StockNumero).Label("peso"),
		rule.Field(&f.TemperatureC,
			rule.DecimalBetween(0, 2).Message(mensajes.StockDecimales),
			rule.Min(0.01).Message(mensajes.TemperaturaPositiva),
		).Invalid(mensajes.StockNumero).Label("temperatura"),
		rule.Field(&f.HeartRate, rule.Min(1).Message(mensajes.FrecuenciaPositiva)).Label("frecuencia cardíaca"),
		rule.Field(&f.RespiratoryRate, rule.Min(1).Message(mensajes.FrecuenciaPositiva)).Label("frecuencia respiratoria"),
		rule.Field(&f.Reason,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(2000).Message(mensajes.Maximo),
		).Label("motivo"),
		rule.Field(&f.Symptoms, rule.Max(2000).Message(mensajes.Maximo)).Label("síntomas"),
		rule.Field(&f.Diagnosis,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(2000).Message(mensajes.Maximo),
		).Label("diagnóstico"),
		rule.Field(&f.Treatment, rule.Max(2000).Message(mensajes.Maximo)).Label("tratamiento"),
		rule.Field(&f.Observations, rule.Max(2000).Message(mensajes.Maximo)).Label("observaciones"),
		rule.Field(&f.Products, rule.Max(50).Message("No puedes agregar más de 50 productos")),
		rule.Field(&f.PreventiveTreatments, rule.Max(20).Message("No puedes agregar más de 20 tratamientos preventivos")),
	)
}

type consultationProductResponse struct {
	ID                  uuid.UUID       `json:"id"`
	ProductID           uuid.UUID       `json:"product_id"`
	ProductName         string          `json:"product_name"`
	Quantity            numeric.Decimal `json:"quantity"`
	UnitPrice           float64         `json:"unit_price"`
	Subtotal            float64         `json:"subtotal"`
	AdministrationRoute *string         `json:"administration_route"`
}

type preventiveTreatmentSummary struct {
	ID                uuid.UUID                      `json:"id"`
	ProductID         *uuid.UUID                     `json:"product_id"`
	ProductName       string                         `json:"product_name"`
	Type              models.PreventiveTreatmentType `json:"type"`
	BiologicalName    string                         `json:"biological_name"`
	Laboratory        *string                        `json:"laboratory"`
	Lot               *string                        `json:"lot"`
	LotExpirationDate *date.Date                     `json:"lot_expiration_date"`
	ApplicationDate   date.Date                      `json:"application_date"`
	NextDoseDate      *date.Date                     `json:"next_dose_date"`
}

type consultationResponse struct {
	ID               uuid.UUID                     `json:"id"`
	AppointmentID    *uuid.UUID                    `json:"appointment_id"`
	PetID            uuid.UUID                     `json:"pet_id"`
	PetName          string                        `json:"pet_name"`
	OwnerID          uuid.UUID                     `json:"owner_id"`
	OwnerName        string                        `json:"owner_name"`
	VeterinarianID   uuid.UUID                     `json:"veterinarian_id"`
	VeterinarianName string                        `json:"veterinarian_name"`
	ConsultedAt      time.Time                     `json:"consulted_at"`
	WeightKg         *numeric.Decimal              `json:"weight_kg"`
	TemperatureC     *numeric.Decimal              `json:"temperature_c"`
	HeartRate        *int                          `json:"heart_rate"`
	RespiratoryRate  *int                          `json:"respiratory_rate"`
	Reason           string                        `json:"reason"`
	Symptoms         *string                       `json:"symptoms"`
	Diagnosis        string                        `json:"diagnosis"`
	Treatment        *string                       `json:"treatment"`
	Observations     *string                       `json:"observations"`
	Products         []consultationProductResponse `json:"products"`
	Preventives      []preventiveTreatmentSummary  `json:"preventive_treatments"`
	Total            float64                       `json:"total"`
	CreatedAt        time.Time                     `json:"created_at"`
	UpdatedAt        time.Time                     `json:"updated_at"`
}

func toResponse(r *web.Request, consultation models.Consultation) consultationResponse {
	location := services.From(r).Location

	petName := ""
	ownerID := uuid.Nil()
	ownerName := ""
	if consultation.Pet != nil {
		petName = consultation.Pet.Name
		ownerID = consultation.Pet.OwnerID
		if consultation.Pet.Owner != nil {
			ownerName = consultation.Pet.Owner.Name
		}
	}

	veterinarianName := ""
	if consultation.Veterinarian != nil && consultation.Veterinarian.User != nil {
		veterinarianName = consultation.Veterinarian.User.Name
	}

	products := make([]consultationProductResponse, 0, len(consultation.Products))
	var total float64
	for _, line := range consultation.Products {
		productName := ""
		if line.Product != nil {
			productName = line.Product.Name
		}
		subtotal := money.Round(line.Quantity.Float64() * line.UnitPrice)
		total = money.Round(total + subtotal)
		products = append(products, consultationProductResponse{
			ID:                  line.ID,
			ProductID:           line.ProductID,
			ProductName:         productName,
			Quantity:            line.Quantity,
			UnitPrice:           line.UnitPrice,
			Subtotal:            subtotal,
			AdministrationRoute: line.AdministrationRoute,
		})
	}

	preventives := make([]preventiveTreatmentSummary, 0, len(consultation.PreventiveTreatments))
	for _, treatment := range consultation.PreventiveTreatments {
		productName := ""
		if treatment.Product != nil {
			productName = treatment.Product.Name
		}
		preventives = append(preventives, preventiveTreatmentSummary{
			ID:                treatment.ID,
			ProductID:         treatment.ProductID,
			ProductName:       productName,
			Type:              treatment.Type,
			BiologicalName:    treatment.BiologicalName,
			Laboratory:        treatment.Laboratory,
			Lot:               treatment.Lot,
			LotExpirationDate: treatment.LotExpirationDate,
			ApplicationDate:   treatment.ApplicationDate,
			NextDoseDate:      treatment.NextDoseDate,
		})
	}

	return consultationResponse{
		ID:               consultation.ID,
		AppointmentID:    consultation.AppointmentID,
		PetID:            consultation.PetID,
		PetName:          petName,
		OwnerID:          ownerID,
		OwnerName:        ownerName,
		VeterinarianID:   consultation.VeterinarianID,
		VeterinarianName: veterinarianName,
		ConsultedAt:      consultation.ConsultedAt.In(location),
		WeightKg:         consultation.WeightKg,
		TemperatureC:     consultation.TemperatureC,
		HeartRate:        consultation.HeartRate,
		RespiratoryRate:  consultation.RespiratoryRate,
		Reason:           consultation.Reason,
		Symptoms:         consultation.Symptoms,
		Diagnosis:        consultation.Diagnosis,
		Treatment:        consultation.Treatment,
		Observations:     consultation.Observations,
		Products:         products,
		Preventives:      preventives,
		Total:            total,
		CreatedAt:        consultation.CreatedAt.In(location),
		UpdatedAt:        consultation.UpdatedAt.In(location),
	}
}

// Index lista consultas segun el rol
// Admin y veterinarios ven todas y el propietario solo las de sus mascotas
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnyConsultation()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Query[models.Consultation]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user", "products", "products.product", "preventive_treatments", "preventive_treatments.product")

	if user.IsPropietario() {
		owner, err := actions.OwnerForUser(r, user)
		if err != nil {
			return web.Fail(err)
		}
		if owner == nil {
			return web.Abortf(http.StatusForbidden, mensajes.PropietarioNoVinculado)
		}
		query = query.WhereHas("pet", func(p *model.Builder[models.Pet]) *model.Builder[models.Pet] {
			return p.WhereEq("owner_id", owner.ID)
		})
	}

	if filters.PetID != "" {
		petID, err := uuid.Parse(filters.PetID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.MascotaInvalida)
		}
		query = query.WhereEq("pet_id", petID)
	}

	if filters.VeterinarianID != "" {
		veterinarianID, err := uuid.Parse(filters.VeterinarianID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioInvalido)
		}
		query = query.WhereEq("veterinarian_id", veterinarianID)
	}

	location := services.From(r).Location

	var fromDate, toDate *date.Date
	if filters.From != "" {
		parsed, err := date.Parse(filters.From)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaDesdeInvalida)
		}
		fromDate = &parsed
	}
	if filters.To != "" {
		parsed, err := date.Parse(filters.To)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaHastaInvalida)
		}
		toDate = &parsed
	}
	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.RangoInvertido)
	}
	if fromDate != nil {
		query = query.Where("consulted_at", ">=", fromDate.In(location).UTC())
	}
	if toDate != nil {
		query = query.Where("consulted_at", "<", toDate.AddDays(1).In(location).UTC())
	}

	page, err := query.
		OrderByDesc("consulted_at").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(consultation models.Consultation) consultationResponse {
		return toResponse(r, consultation)
	}))
}

func Show(r *web.Request) *web.Response {
	consultation, err := model.Query[models.Consultation]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user", "products", "products.product", "preventive_treatments", "preventive_treatments.product").
		FromRoute(r, "consultation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewConsultation(&consultation)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, consultation)})
}

// Store registra una consulta, sus productos y descuenta el stock en una sola transaccion
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateConsultation()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	veterinarian, fail := resolveConsultationVeterinarian(r, user, form.VeterinarianID)
	if fail != nil {
		return fail
	}

	pet, err := model.Find[models.Pet](r, form.PetID)
	if err != nil {
		return web.Fail(err)
	}

	var appointment *models.Appointment
	if form.AppointmentID != nil {
		found, err := model.Find[models.Appointment](r, *form.AppointmentID)
		if err != nil {
			return web.Fail(err)
		}
		appointment = &found
		if appointment.PetID != pet.ID {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaMascotaInvalida)
		}
		if appointment.VeterinarianID != veterinarian.ID {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaVeterinarioInvalido)
		}
		if appointment.Status != models.AppointmentProgramada && appointment.Status != models.AppointmentEnAtencion {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaCerradaConsulta)
		}
	}

	lines := aggregateLines(form.Products)
	productIDs := uniqueProductIDs(lines)

	consultedAt := date.Now(r)
	if form.ConsultedAt != nil {
		consultedAt = *form.ConsultedAt
	}

	preventiveInputs, fail := preparePreventiveTreatments(r, &form, veterinarian, pet.ID, consultedAt)
	if fail != nil {
		return fail
	}
	for _, input := range preventiveInputs {
		if input.ProductID != nil && !containsProductID(productIDs, *input.ProductID) {
			productIDs = append(productIDs, *input.ProductID)
		}
	}
	products, err := loadProducts(r, productIDs)
	if err != nil {
		return web.Fail(err)
	}
	if len(products) != len(productIDs) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoInactivo)
	}
	for _, product := range products {
		if !product.IsActive {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoInactivo)
		}
	}

	consultation, err := db.TransactionValue(r, func(ctx context.Context) (models.Consultation, error) {
		lockedPet, err := model.Query[models.Pet]().
			WhereEq("id", pet.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.Consultation{}, err
		}

		var lockedAppointment *models.Appointment
		if appointment != nil {
			appt, err := model.Query[models.Appointment]().
				WhereEq("id", appointment.ID).
				LockForUpdate().
				First(ctx)
			if err != nil {
				return models.Consultation{}, err
			}
			if appt.PetID != lockedPet.ID {
				return models.Consultation{}, errAppointmentPet
			}
			if appt.VeterinarianID != veterinarian.ID {
				return models.Consultation{}, errAppointmentVet
			}
			if appt.Status != models.AppointmentProgramada && appt.Status != models.AppointmentEnAtencion {
				return models.Consultation{}, errAppointmentClosed
			}
			lockedAppointment = &appt
		}

		lockedProducts := make(map[uuid.UUID]models.Product, len(productIDs))
		needs := make(map[uuid.UUID]numeric.Decimal, len(productIDs))
		for _, line := range lines {
			needs[line.ProductID] = needs[line.ProductID].Add(line.Quantity)
		}
		for _, input := range preventiveInputs {
			if input.ProductID != nil {
				needs[*input.ProductID] = needs[*input.ProductID].Add(numeric.MustParse("1.00"))
			}
		}
		for _, productID := range productIDs {
			product, err := model.Query[models.Product]().
				WhereEq("id", productID).
				LockForUpdate().
				First(ctx)
			if err != nil {
				return models.Consultation{}, err
			}
			if !product.IsActive {
				return models.Consultation{}, errProductInactive
			}
			if product.TrackStock {
				if product.CurrentStock.Cmp(needs[productID]) < 0 {
					return models.Consultation{}, insufficientStockError{ProductName: product.Name}
				}
			}
			lockedProducts[productID] = product
		}

		consultation := models.Consultation{
			AppointmentID:   form.AppointmentID,
			PetID:           lockedPet.ID,
			VeterinarianID:  veterinarian.ID,
			ConsultedAt:     consultedAt.UTC(),
			WeightKg:        form.WeightKg,
			TemperatureC:    form.TemperatureC,
			HeartRate:       form.HeartRate,
			RespiratoryRate: form.RespiratoryRate,
			Reason:          form.Reason,
			Symptoms:        form.Symptoms,
			Diagnosis:       form.Diagnosis,
			Treatment:       form.Treatment,
			Observations:    form.Observations,
		}
		if err := model.Create(ctx, &consultation); err != nil {
			return models.Consultation{}, err
		}

		// Los preventivos quedan ligados a la consulta recien creada
		for i := range preventiveInputs {
			consultationID := consultation.ID
			preventiveInputs[i].ConsultationID = &consultationID
		}

		for _, line := range lines {
			product := lockedProducts[line.ProductID]
			unitPrice := 0.0
			if product.SalePrice != nil {
				unitPrice = *product.SalePrice
			}
			line := models.ConsultationProduct{
				ConsultationID:      consultation.ID,
				ProductID:           line.ProductID,
				Quantity:            line.Quantity,
				UnitPrice:           unitPrice,
				AdministrationRoute: line.AdministrationRoute,
			}
			if err := model.Create(ctx, &line); err != nil {
				return models.Consultation{}, err
			}
		}

		for _, input := range preventiveInputs {
			var product *models.Product
			if input.ProductID != nil {
				locked := lockedProducts[*input.ProductID]
				product = &locked
			}

			treatment, err := actions.NewPreventiveTreatment(input, product)
			if err != nil {
				return models.Consultation{}, err
			}
			if err := model.Create(ctx, &treatment); err != nil {
				return models.Consultation{}, err
			}
		}

		for _, productID := range productIDs {
			product := lockedProducts[productID]
			if !product.TrackStock {
				continue
			}
			newStock := product.CurrentStock.Sub(needs[productID])
			if err := model.Update(ctx, &product, db.Values{"current_stock": newStock}); err != nil {
				return models.Consultation{}, err
			}
		}

		if form.WeightKg != nil {
			if err := model.Update(ctx, &lockedPet, db.Values{"current_weight_kg": form.WeightKg}); err != nil {
				return models.Consultation{}, err
			}
		}

		if lockedAppointment != nil {
			if err := model.Update(ctx, lockedAppointment, db.Values{"status": models.AppointmentCompletada}); err != nil {
				return models.Consultation{}, err
			}
		}

		return consultation, nil
	})
	if err != nil {
		switch {
		case errors.Is(err, errAppointmentPet):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaMascotaInvalida)
		case errors.Is(err, errAppointmentVet):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaVeterinarioInvalido)
		case errors.Is(err, errAppointmentClosed):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaCerradaConsulta)
		case errors.Is(err, errProductInactive):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoInactivo)
		case errors.Is(err, actions.ErrPreventiveVacunaLot):
			return web.Invalid("preventive_treatments", mensajes.VacunaLoteRequerido)
		case errors.Is(err, actions.ErrPreventiveBiologicalName):
			return web.Invalid("preventive_treatments", mensajes.Requerido)
		case errors.Is(err, actions.ErrPreventiveLotExpiration):
			return web.Invalid("preventive_treatments", mensajes.LoteVencimientoMenor)
		case errors.Is(err, actions.ErrPreventiveProductInactive):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoInactivo)
		}

		var stockErr insufficientStockError
		if errors.As(err, &stockErr) {
			return web.Abortf(http.StatusConflict, "%s %s", mensajes.StockInsuficiente, stockErr.ProductName)
		}

		return web.Fail(err)
	}

	loaded, err := loadConsultation(r, consultation.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, loaded)}).WithStatus(http.StatusCreated)
}

// resolveConsultationVeterinarian decide con que perfil queda la consulta
// El veterinario usa su propio perfil y el admin puede elegir uno o usar el suyo
func resolveConsultationVeterinarian(ctx context.Context, user *models.User, sent *uuid.UUID) (*models.Veterinarian, *web.Response) {
	own, err := actions.VeterinarianForUser(ctx, user)
	if err != nil {
		return nil, web.Fail(err)
	}
	if own != nil && !own.IsActive {
		return nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
	}

	if user.IsVeterinario() {
		if own == nil {
			return nil, web.Abortf(http.StatusForbidden, mensajes.VeterinarioNoVinculado)
		}
		if sent != nil && *sent != own.ID {
			return nil, web.Abortf(http.StatusForbidden, mensajes.SoloConsultaPropia)
		}
		return own, nil
	}

	if !user.IsAdmin() {
		return nil, web.Abort(http.StatusForbidden)
	}

	if sent != nil {
		veterinarian, err := model.Query[models.Veterinarian]().
			With("user").
			WhereEq("id", *sent).
			First(ctx)
		if err != nil {
			return nil, web.Fail(err)
		}
		if !veterinarian.IsActive || (veterinarian.User != nil && !veterinarian.User.IsActive) {
			return nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
		}
		return &veterinarian, nil
	}

	if own != nil {
		return own, nil
	}

	return nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioRequerido)
}

type consultationLine struct {
	ProductID           uuid.UUID
	Quantity            numeric.Decimal
	AdministrationRoute *string
}

func aggregateLines(items []ConsultationProductRequest) []consultationLine {
	order := make([]string, 0, len(items))
	byKey := make(map[string]consultationLine, len(items))

	for _, item := range items {
		route := ""
		if item.AdministrationRoute != nil {
			route = *item.AdministrationRoute
		}
		key := item.ProductID.String() + "|" + route

		if existing, ok := byKey[key]; ok {
			existing.Quantity = existing.Quantity.Add(item.Quantity)
			byKey[key] = existing
			continue
		}

		byKey[key] = consultationLine{
			ProductID:           item.ProductID,
			Quantity:            item.Quantity,
			AdministrationRoute: item.AdministrationRoute,
		}
		order = append(order, key)
	}

	lines := make([]consultationLine, 0, len(order))
	for _, key := range order {
		lines = append(lines, byKey[key])
	}

	return lines
}

func uniqueProductIDs(lines []consultationLine) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(lines))
	ids := make([]uuid.UUID, 0, len(lines))

	for _, line := range lines {
		if seen[line.ProductID] {
			continue
		}
		seen[line.ProductID] = true
		ids = append(ids, line.ProductID)
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].String() < ids[j].String()
	})

	return ids
}

func totalQuantity(lines []consultationLine, productID uuid.UUID) numeric.Decimal {
	total := numeric.Decimal{}
	for _, line := range lines {
		if line.ProductID == productID {
			total = total.Add(line.Quantity)
		}
	}

	return total
}

// preparePreventiveTreatments convierte los preventivos del payload en inputs listos
// Sin fecha de aplicacion queda la fecha de la consulta en hora de Bogota
func preparePreventiveTreatments(
	r *web.Request,
	form *StoreRequest,
	veterinarian *models.Veterinarian,
	petID uuid.UUID,
	consultedAt time.Time,
) ([]actions.PreventiveTreatmentInput, *web.Response) {
	inputs := make([]actions.PreventiveTreatmentInput, 0, len(form.PreventiveTreatments))
	defaultDate := date.Of(consultedAt.In(services.From(r).Location))

	for _, item := range form.PreventiveTreatments {
		applicationDate := defaultDate
		if item.ApplicationDate != nil {
			applicationDate = *item.ApplicationDate
			if applicationDate.After(date.TodayIn(r, services.From(r).Location)) {
				return nil, web.Invalid("preventive_treatments", mensajes.FechaAplicacionFutura)
			}
		}
		if item.LotExpirationDate != nil && item.LotExpirationDate.Before(applicationDate) {
			return nil, web.Invalid("preventive_treatments", mensajes.LoteVencimientoMenor)
		}
		if item.NextDoseDate != nil && !item.NextDoseDate.After(applicationDate) {
			return nil, web.Invalid("preventive_treatments", mensajes.ProximaDosisMayor)
		}

		inputs = append(inputs, actions.PreventiveTreatmentInput{
			PetID:             petID,
			VeterinarianID:    veterinarian.ID,
			Type:              item.Type,
			BiologicalName:    item.BiologicalName,
			Laboratory:        item.Laboratory,
			Lot:               item.Lot,
			ProductID:         item.ProductID,
			ApplicationDate:   applicationDate,
			LotExpirationDate: item.LotExpirationDate,
			NextDoseDate:      item.NextDoseDate,
			AdministeredDose:  item.AdministeredDose,
			Notes:             item.Notes,
		})
	}

	return inputs, nil
}

func containsProductID(ids []uuid.UUID, id uuid.UUID) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}

	return false
}

func loadProducts(ctx context.Context, ids []uuid.UUID) ([]models.Product, error) {
	if len(ids) == 0 {
		return []models.Product{}, nil
	}

	return model.Query[models.Product]().WhereIn("id", ids).Get(ctx)
}

func loadConsultation(ctx context.Context, id uuid.UUID) (models.Consultation, error) {
	return model.Query[models.Consultation]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user", "appointment", "products", "products.product", "preventive_treatments", "preventive_treatments.product").
		WhereEq("id", id).
		First(ctx)
}
