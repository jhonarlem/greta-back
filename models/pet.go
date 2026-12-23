package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Species y Sex son tipos propios para que el compilador nos avise si llega un valor raro
type Species string

const (
	SpeciesPerro   Species = "perro"
	SpeciesGato    Species = "gato"
	SpeciesAve     Species = "ave"
	SpeciesConejo  Species = "conejo"
	SpeciesReptil  Species = "reptil"
	SpeciesHamster Species = "hamster"
	SpeciesCobaya  Species = "cobaya"
	SpeciesHuron   Species = "huron"
	SpeciesTortuga Species = "tortuga"
	SpeciesPez     Species = "pez"
	SpeciesCerdo   Species = "cerdo"
	SpeciesCaballo Species = "caballo"
	SpeciesOveja   Species = "oveja"
	SpeciesCabra   Species = "cabra"
	SpeciesErizo   Species = "erizo"
	SpeciesOtro    Species = "otro"
)

// AllSpecies concentra las especies aceptadas para validar y filtrar mascotas.
var AllSpecies = []Species{
	SpeciesPerro,
	SpeciesGato,
	SpeciesAve,
	SpeciesConejo,
	SpeciesReptil,
	SpeciesHamster,
	SpeciesCobaya,
	SpeciesHuron,
	SpeciesTortuga,
	SpeciesPez,
	SpeciesCerdo,
	SpeciesCaballo,
	SpeciesOveja,
	SpeciesCabra,
	SpeciesErizo,
	SpeciesOtro,
}

func (s Species) Valid() bool {
	for _, species := range AllSpecies {
		if species == s {
			return true
		}
	}
	return false
}

type Sex string

const (
	SexMacho  Sex = "macho"
	SexHembra Sex = "hembra"
)

// PetStatus maneja la baja de la mascota sin borrar el registro
// Una mascota fallecida se conserva porque puede tener historia clinica
type PetStatus string

const (
	PetStatusActiva    PetStatus = "activa"
	PetStatusInactiva  PetStatus = "inactiva"
	PetStatusFallecida PetStatus = "fallecida"
)

// Pet es la mascota que atiende la clinica
// OwnerID apunta a third_parties porque el propietario ya vive ahi
// El microchip es unico cuando viene y el peso nunca puede ser negativo
type Pet struct {
	ID              uuid.UUID        `json:"id"`
	OwnerID         uuid.UUID        `json:"owner_id"`
	Name            string           `json:"name"`
	Species         Species          `json:"species"`
	Breed           *string          `json:"breed"`
	Sex             Sex              `json:"sex"`
	BirthDateApprox *date.Date       `json:"birth_date_approx"`
	Color           *string          `json:"color"`
	Neutered        bool             `json:"neutered" db:",default"`
	MicrochipNumber *string          `json:"microchip_number"`
	CurrentWeightKg *numeric.Decimal `json:"current_weight_kg"`
	Status          PetStatus        `json:"status" db:",default"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`

	Owner *ThirdParty `json:"owner,omitzero" model:"belongs_to"`
}

func (Pet) TableName() string {
	return "pets"
}
