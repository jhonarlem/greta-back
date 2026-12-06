package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	TokenTTL time.Duration
	Location *time.Location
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

	return Services{
		TokenTTL: time.Duration(hours) * time.Hour,
		Location: location,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
