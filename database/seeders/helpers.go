package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// Colombia no tiene horario de verano: una zona fija evita depender de tzdata.
var seedLocation = time.FixedZone("COT", -5*60*60)

func seedPtr[T any](value T) *T {
	return &value
}

func seedNow(ctx context.Context) time.Time {
	return date.Now(ctx).In(seedLocation)
}

func seedToday(ctx context.Context) date.Date {
	return date.Of(seedNow(ctx))
}

func seedRelativeDate(ctx context.Context, days int, hour, minute int) time.Time {
	now := seedNow(ctx)
	return time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, seedLocation).
		AddDate(0, 0, days).
		UTC()
}

// productSKU arma un EAN-13 de demostracion con prefijo colombiano y digito valido.
func productSKU(sequence int) string {
	base := fmt.Sprintf("770%09d", sequence)
	sum := 0
	for index := 0; index < len(base); index++ {
		digit := int(base[index] - '0')
		if index%2 == 0 {
			sum += digit
		} else {
			sum += digit * 3
		}
	}
	check := (10 - sum%10) % 10
	return fmt.Sprintf("%s%d", base, check)
}

// seedCheckDigit calcula el DV modulo 11 de un NIT colombiano.
func seedCheckDigit(documentNumber string) int {
	digits := make([]int, 0, len(documentNumber))
	for _, char := range documentNumber {
		if char >= '0' && char <= '9' {
			digits = append(digits, int(char-'0'))
		}
	}
	weights := []int{3, 7, 13, 17, 19, 23, 29, 37, 41, 43, 47, 53, 59, 67, 71}
	sum := 0
	for index := 0; index < len(digits) && index < len(weights); index++ {
		sum += digits[len(digits)-1-index] * weights[index]
	}
	remainder := sum % 11
	if remainder > 1 {
		return 11 - remainder
	}
	return remainder
}

func seedMunicipalityByCode(ctx context.Context, code string) (models.Municipality, error) {
	return model.Query[models.Municipality]().WhereEq("code", code).First(ctx)
}

func seedMunicipalitiesByCode(ctx context.Context, codes []string) (map[string]models.Municipality, error) {
	result := make(map[string]models.Municipality, len(codes))
	for _, code := range codes {
		municipality, err := seedMunicipalityByCode(ctx, code)
		if err != nil {
			return nil, err
		}
		result[code] = municipality
	}
	return result, nil
}

func seedUserByEmail(ctx context.Context, email string) (models.User, error) {
	return model.Query[models.User]().WhereEq("email", email).First(ctx)
}

func seedUsersByEmail(ctx context.Context) (map[string]models.User, error) {
	rows, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]models.User, len(rows))
	for _, row := range rows {
		result[row.Email] = row
	}
	return result, nil
}

func seedThirdPartyByDocument(ctx context.Context, documentNumber string) (models.ThirdParty, error) {
	return model.Query[models.ThirdParty]().WhereEq("document_number", documentNumber).First(ctx)
}

func seedThirdPartyWithMunicipality(ctx context.Context, documentNumber string) (models.ThirdParty, error) {
	return model.Query[models.ThirdParty]().
		With("municipality").
		WhereEq("document_number", documentNumber).
		First(ctx)
}

func seedPetByOwner(ctx context.Context, ownerDocument, petName string) (models.Pet, error) {
	owner, err := seedThirdPartyByDocument(ctx, ownerDocument)
	if err != nil {
		return models.Pet{}, err
	}
	return model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", petName).
		First(ctx)
}

func seedVeterinarianByEmail(ctx context.Context, email string) (models.Veterinarian, error) {
	user, err := seedUserByEmail(ctx, email)
	if err != nil {
		return models.Veterinarian{}, err
	}
	return model.Query[models.Veterinarian]().WhereEq("user_id", user.ID).First(ctx)
}
