package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	TokenTTL          time.Duration
	Location          *time.Location
	PageSize          int
	DoseThresholdDays int
	TaxResponsible    bool
}

func New(env *config.Env, app *laravel.App) Services {
	hours := env.Int("API_TOKEN_TTL_HOURS", 168)
	if hours <= 0 {
		hours = 168
	}

	location, err := time.LoadLocation(env.String("APP_TIMEZONE", "America/Bogota"))
	if err != nil {
		location = time.FixedZone("COT", -5*60*60)
	}

	pageSize := env.Int("PAGINATION_PER_PAGE", 20)
	if pageSize <= 0 {
		pageSize = 20
	}

	threshold := env.Int("DOSIS_UMBRAL_DIAS", 30)
	if threshold <= 0 {
		threshold = 30
	}

	return Services{
		TokenTTL:          time.Duration(hours) * time.Hour,
		Location:          location,
		PageSize:          pageSize,
		DoseThresholdDays: threshold,
		TaxResponsible:    env.Bool("COMPANY_TAX_RESPONSIBLE", false),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
