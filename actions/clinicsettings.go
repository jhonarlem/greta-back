package actions

import (
	"context"
	"errors"

	"go.laravel.com/model"

	"app/models"
)

var ErrClinicSettingsMissing = errors.New("clinic settings not configured")

// ClinicSettingsFor carga la configuracion singleton de la veterinaria
func ClinicSettingsFor(ctx context.Context) (models.ClinicSetting, error) {
	settings, err := model.Query[models.ClinicSetting]().
		With("municipality").
		First(ctx)
	if err != nil {
		return models.ClinicSetting{}, err
	}

	return settings, nil
}
