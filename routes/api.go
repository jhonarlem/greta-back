package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/services"
)

const apiVersion = "0.1.0"

type versionResponse struct {
	Status      string `json:"status"`
	AppName     string `json:"app_name"`
	Version     string `json:"version"`
	Environment string `json:"environment"`
	Timestamp   string `json:"timestamp"`
}

func API(route *routing.Router, cfg *config.Config) {
	authRoutes(route)
	userRoutes(route)
	catalogRoutes(route)
	thirdPartyRoutes(route)
	petRoutes(route)
	veterinarianRoutes(route)
	appointmentRoutes(route)
	productRoutes(route)
	consultationRoutes(route)
	preventiveTreatmentRoutes(route)
	medicalHistoryRoutes(route)
	clinicSettingsRoutes(route)
	saleRoutes(route)
	docsRoutes(route)

	route.Get("/version", version)
}

// Version devuelve los datos basicos para saber que la API esta viva
// El nombre sale de APP_NAME y el entorno sale de APP_ENV
func version(r *web.Request) *web.Response {
	cfg := config.From(r)

	return web.JSON(versionResponse{
		Status:      "success",
		AppName:     cfg.App.Name,
		Version:     apiVersion,
		Environment: string(cfg.App.Env),
		Timestamp:   date.Now(r).In(services.From(r).Location).Format(time.RFC3339),
	})
}
