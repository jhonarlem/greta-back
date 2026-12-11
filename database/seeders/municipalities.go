package seeders

import (
	"context"
	_ "embed"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

//go:embed data/municipalities.json
var municipalitiesData []byte

type municipalityFile struct {
	Data []struct {
		ID         int64  `json:"id"`
		Code       string `json:"code"`
		Name       string `json:"name"`
		Department string `json:"department"`
	} `json:"data"`
}

// municipalities carga el catalogo DANE una sola vez
// Si la tabla ya tiene datos no hace nada para evitar duplicados
func municipalities(ctx context.Context) error {
	var file municipalityFile
	if err := json.Unmarshal(municipalitiesData, &file); err != nil {
		return err
	}

	count, err := db.Table("municipalities").Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	rows := make([]models.Municipality, 0, len(file.Data))
	for _, item := range file.Data {
		rows = append(rows, models.Municipality{
			APIID:      item.ID,
			Code:       item.Code,
			Name:       item.Name,
			Department: item.Department,
		})
	}

	return model.InsertMany(ctx, rows)
}
