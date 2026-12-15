package actions

import (
	"context"
	"errors"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrPreventiveVacunaLot       = errors.New("preventive vacuna needs lot and laboratory")
	ErrPreventiveBiologicalName  = errors.New("preventive needs biological name")
	ErrPreventiveLotExpiration   = errors.New("preventive lot expiration before application")
	ErrPreventiveProductInactive = errors.New("preventive product inactive")
)

type InsufficientPreventiveStockError struct {
	ProductName string
}

func (e InsufficientPreventiveStockError) Error() string {
	return "insufficient stock: " + e.ProductName
}

// PreventiveTreatmentInput trae los datos de un tratamiento preventivo
// ProductID es opcional: sin producto el biológico se registra solo como texto del carné
type PreventiveTreatmentInput struct {
	PetID             uuid.UUID
	ConsultationID    *uuid.UUID
	VeterinarianID    uuid.UUID
	Type              models.PreventiveTreatmentType
	BiologicalName    *string
	Laboratory        *string
	Lot               *string
	ProductID         *uuid.UUID
	ApplicationDate   date.Date
	LotExpirationDate *date.Date
	NextDoseDate      *date.Date
	AdministeredDose  *string
	Notes             *string
}

// RegisterPreventiveTreatment crea el tratamiento en su propia transaccion
// Si llega product_id bloquea el producto valida el inventario y descuenta una dosis
func RegisterPreventiveTreatment(ctx context.Context, input PreventiveTreatmentInput) (models.PreventiveTreatment, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PreventiveTreatment, error) {
		var product *models.Product
		if input.ProductID != nil {
			locked, err := model.Query[models.Product]().
				WhereEq("id", *input.ProductID).
				LockForUpdate().
				First(ctx)
			if err != nil {
				return models.PreventiveTreatment{}, err
			}
			if !locked.IsActive {
				return models.PreventiveTreatment{}, ErrPreventiveProductInactive
			}
			product = &locked
		}

		treatment, err := buildPreventiveTreatment(input, product)
		if err != nil {
			return models.PreventiveTreatment{}, err
		}
		if err := model.Create(ctx, &treatment); err != nil {
			return models.PreventiveTreatment{}, err
		}

		if product != nil && product.TrackStock {
			newStock := product.CurrentStock.Sub(numeric.MustParse("1.00"))
			if newStock.Cmp(numeric.Decimal{}) < 0 {
				return models.PreventiveTreatment{}, InsufficientPreventiveStockError{ProductName: product.Name}
			}
			if err := model.Update(ctx, product, db.Values{"current_stock": newStock}); err != nil {
				return models.PreventiveTreatment{}, err
			}
		}

		return treatment, nil
	})
}

// validatePreventiveTreatment revisa lote y laboratorio de las vacunas
// la fecha de vencimiento del lote y el nombre manual cuando no hay producto
func validatePreventiveTreatment(input PreventiveTreatmentInput) error {
	if input.Type == models.PreventiveTreatmentVacuna {
		if input.Lot == nil || strings.TrimSpace(*input.Lot) == "" ||
			input.Laboratory == nil || strings.TrimSpace(*input.Laboratory) == "" {
			return ErrPreventiveVacunaLot
		}
	}

	if input.LotExpirationDate != nil && input.LotExpirationDate.Before(input.ApplicationDate) {
		return ErrPreventiveLotExpiration
	}

	if input.ProductID == nil {
		if input.BiologicalName == nil || strings.TrimSpace(*input.BiologicalName) == "" {
			return ErrPreventiveBiologicalName
		}
	}

	return nil
}

// NewPreventiveTreatment arma el registro del tratamiento
// Con producto completa el nombre del biológico con el nombre del producto
// El producto debe llegar bloqueado desde la transaccion del llamador
func NewPreventiveTreatment(input PreventiveTreatmentInput, product *models.Product) (models.PreventiveTreatment, error) {
	return buildPreventiveTreatment(input, product)
}

// buildPreventiveTreatment revisa lote y laboratorio y arma la fila del tratamiento
func buildPreventiveTreatment(input PreventiveTreatmentInput, product *models.Product) (models.PreventiveTreatment, error) {
	if err := validatePreventiveTreatment(input); err != nil {
		return models.PreventiveTreatment{}, err
	}

	biologicalName := ""
	if input.BiologicalName != nil {
		biologicalName = strings.TrimSpace(*input.BiologicalName)
	}
	if product != nil && biologicalName == "" {
		biologicalName = product.Name
	}

	return models.PreventiveTreatment{
		PetID:             input.PetID,
		ConsultationID:    input.ConsultationID,
		VeterinarianID:    input.VeterinarianID,
		ProductID:         input.ProductID,
		Type:              input.Type,
		BiologicalName:    biologicalName,
		Laboratory:        input.Laboratory,
		Lot:               input.Lot,
		LotExpirationDate: input.LotExpirationDate,
		ApplicationDate:   input.ApplicationDate,
		NextDoseDate:      input.NextDoseDate,
		AdministeredDose:  input.AdministeredDose,
		Notes:             input.Notes,
	}, nil
}
