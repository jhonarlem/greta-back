package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func consultationProduct(t *testing.T, client *laraveltest.Client, stock int64, salePrice *float64) models.Product {
	t.Helper()

	return client.Create(factories.Product, func(product *models.Product) {
		product.CurrentStock = numeric.FromInt(stock)
		product.MinimumStock = numeric.FromInt(0)
		product.TrackStock = true
		product.SalePrice = salePrice
	})
}

// El veterinario crea una consulta y descuenta stock y actualiza el peso
func TestVetsCanCreateConsultations(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet, func(pet *models.Pet) {
		pet.CurrentWeightKg = decimalPtr("10.00")
	})
	price := 20000.0
	product := consultationProduct(t, client, 10, &price)

	payload := consultationPayload(pet.ID.String())
	payload["products"] = []any{
		consultationLine(product.ID.String(), 2, "oral"),
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertCreated().
		AssertJSONPath("data.reason", "CONTROL GENERAL").
		AssertJSONPath("data.weight_kg", "12.50").
		AssertJSONPath("data.total", 40000).
		AssertJSONPath("data.products.0.product_name", product.Name).
		AssertJSONPath("data.products.0.quantity", "2.00").
		AssertJSONPath("data.veterinarian_id", profile.ID.String())

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(8),
	})
	client.AssertDatabaseHas("pets", db.Values{
		"id":                pet.ID,
		"current_weight_kg": numeric.MustParse("12.50"),
	})
	client.AssertDatabaseCount("consultations", 1)
}

// Una consulta con cita deja la cita completada
func TestConsultationsCompleteTheAppointment(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	payload := consultationPayload(pet.ID.String())
	payload["appointment_id"] = appointment.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertCreated().
		AssertJSONPath("data.appointment_id", appointment.ID.String())

	client.AssertDatabaseHas("appointments", db.Values{
		"id":     appointment.ID,
		"status": "completada",
	})
}

// La cita debe ser de la misma mascota
func TestConsultationsRejectAppointmentPetMismatch(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	otherPet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, otherPet, profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	payload := consultationPayload(pet.ID.String())
	payload["appointment_id"] = appointment.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La cita no corresponde a la mascota")
}

// La cita debe ser del veterinario autenticado
func TestConsultationsRejectAppointmentVetMismatch(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	otherVet := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, otherVet, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	payload := consultationPayload(pet.ID.String())
	payload["appointment_id"] = appointment.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La cita pertenece a otro veterinario")
}

// Una cita cerrada no recibe consulta
func TestConsultationsRejectClosedAppointments(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentCompletada)

	payload := consultationPayload(pet.ID.String())
	payload["appointment_id"] = appointment.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "No se puede registrar una consulta para una cita cerrada")
}

// Un producto inactivo no se puede usar
func TestConsultationsRejectInactiveProducts(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := client.Create(factories.Product.State(factories.InactiveProduct))

	payload := consultationPayload(pet.ID.String())
	payload["products"] = []any{
		consultationLine(product.ID.String(), 1, "oral"),
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El producto no existe o no está activo")
}

// La cantidad debe ser mayor que cero
func TestConsultationsRejectInvalidQuantity(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := consultationProduct(t, client, 10, nil)

	payload := consultationPayload(pet.ID.String())
	payload["products"] = []any{
		consultationLine(product.ID.String(), 0, "oral"),
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La cantidad debe ser mayor que cero")
}

// El mismo producto y la misma via se agrupan en una linea
func TestConsultationsGroupRepeatedLines(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	price := float64(10000)
	product := consultationProduct(t, client, 10, &price)

	payload := consultationPayload(pet.ID.String())
	payload["products"] = []any{
		consultationLine(product.ID.String(), 1, "oral"),
		consultationLine(product.ID.String(), 2, "oral"),
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertCreated().
		AssertJSONCount("data.products", 1).
		AssertJSONPath("data.products.0.quantity", "3.00").
		AssertJSONPath("data.total", 30000)

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(7),
	})
}

// El mismo producto con vias distintas se mantiene en dos lineas
func TestConsultationsKeepDifferentAdministrationRoutes(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	price := float64(10000)
	product := consultationProduct(t, client, 10, &price)

	payload := consultationPayload(pet.ID.String())
	payload["products"] = []any{
		consultationLine(product.ID.String(), 1, "oral"),
		consultationLine(product.ID.String(), 2, "topica"),
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertCreated().
		AssertJSONCount("data.products", 2).
		AssertJSONPath("data.total", 30000)

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(7),
	})
}

// Sin stock no se crea la consulta y todo queda igual
func TestConsultationsRejectInsufficientStock(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet, func(pet *models.Pet) {
		pet.CurrentWeightKg = decimalPtr("10.00")
	})
	appointment := createAppointment(t, client, pet, profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	price := float64(10000)
	product := consultationProduct(t, client, 1, &price)

	payload := consultationPayload(pet.ID.String())
	payload["appointment_id"] = appointment.ID.String()
	payload["products"] = []any{
		consultationLine(product.ID.String(), 2, "oral"),
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertConflict().
		AssertJSONPath("message", "No hay stock suficiente para el producto "+product.Name)

	client.AssertDatabaseCount("consultations", 0)
	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(1),
	})
	client.AssertDatabaseHas("pets", db.Values{
		"id":                pet.ID,
		"current_weight_kg": numeric.MustParse("10.00"),
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"id":     appointment.ID,
		"status": "programada",
	})
}

// El admin tambien puede registrar consultas y elegir al veterinario
func TestAdminsCanCreateConsultations(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	payload := consultationPayload(pet.ID.String())
	payload["veterinarian_id"] = veterinarian.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertCreated().
		AssertJSONPath("data.veterinarian_id", veterinarian.ID.String())
}

// Si el admin tiene perfil veterinario puede usarlo sin mandar veterinarian_id
func TestAdminsCanUseTheirOwnVetProfile(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	token := tokenForUser(t, client, &admin)
	profile := client.Create(factories.Veterinarian.For("user", admin))
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/consultations", consultationPayload(pet.ID.String())).
		AssertCreated().
		AssertJSONPath("data.veterinarian_id", profile.ID.String())
}

// Un admin sin perfil veterinario debe mandar veterinarian_id
func TestAdminsWithoutVetProfileNeedAVeterinarian(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/consultations", consultationPayload(pet.ID.String())).
		AssertUnprocessable().
		AssertJSONPath("message", "El veterinario es obligatorio")
}

// El veterinario no puede registrar con el perfil de otro
func TestVetsCannotCreateConsultationsForOtherVets(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)

	payload := consultationPayload(pet.ID.String())
	payload["veterinarian_id"] = other.ID.String()

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes registrar consultas con tu propio perfil")
}

// El propietario no crea consultas
func TestOwnersCannotCreateConsultations(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	token := tokenForUser(t, client, &owner)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/consultations", consultationPayload(pet.ID.String())).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token no se puede crear
func TestConsultationsStoreRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/consultations", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}

// La consulta puede registrar preventivos sin doble digitacion
func TestConsultationsCanRegisterPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 5, 30000, models.TaxExento, 0)

	payload := consultationPayload(pet.ID.String())
	payload["preventive_treatments"] = []any{
		map[string]any{
			"type":           "vacuna",
			"product_id":     product.ID.String(),
			"lot":            "rab-2026-01",
			"laboratory":     "msd",
			"next_dose_date": "2027-12-15",
		},
		map[string]any{
			"type":             "desparasitacion",
			"biological_name":  "milbemax",
			"application_date": "2026-12-14",
		},
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertCreated().
		AssertJSONCount("data.preventive_treatments", 2).
		AssertJSONPath("data.preventive_treatments.0.product_name", product.Name).
		AssertJSONPath("data.preventive_treatments.0.biological_name", product.Name).
		AssertJSONPath("data.preventive_treatments.0.application_date", "2026-12-15").
		AssertJSONPath("data.preventive_treatments.1.biological_name", "MILBEMAX")

	client.AssertDatabaseCount("preventive_treatments", 2)
	consultation, err := model.Query[models.Consultation]().
		WhereEq("pet_id", pet.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la consulta: %v", err)
	}
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"pet_id":           pet.ID,
		"consultation_id":  consultation.ID,
		"biological_name":  product.Name,
		"lot":              "RAB-2026-01",
		"application_date": "2026-12-15",
	})
	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(4),
	})
}

// Una vacuna en la consulta tambien exige lote y laboratorio
func TestConsultationsRejectVaccinesWithoutLot(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	payload := consultationPayload(pet.ID.String())
	payload["preventive_treatments"] = []any{
		map[string]any{
			"type":            "vacuna",
			"biological_name": "vacuna antirrabica",
		},
	}

	client.WithToken(token).
		PostJSON("/api/v1/consultations", payload).
		AssertUnprocessable()
}
