package preventivos

import "go.laravel.com/date"

// Status es el estado de la proxima dosis de un tratamiento preventivo
type Status string

const (
	StatusVigente      Status = "vigente"
	StatusProxima      Status = "proxima"
	StatusVencida      Status = "vencida"
	StatusSinProgramar Status = "sin_programar"
)

// StatusFor calcula el estado segun la fecha de hoy y el umbral de dias
// Vencida si ya paso, proxima si cae dentro del umbral y vigente si falta mas
func StatusFor(nextDose *date.Date, today date.Date, thresholdDays int) Status {
	switch {
	case nextDose == nil:
		return StatusSinProgramar
	case nextDose.Before(today):
		return StatusVencida
	case !nextDose.After(today.AddDays(thresholdDays)):
		return StatusProxima
	default:
		return StatusVigente
	}
}

// DaysUntil devuelve los dias que faltan para la proxima dosis
// Devuelve nil cuando el tratamiento no tiene proxima dosis programada
func DaysUntil(today date.Date, nextDose *date.Date) *int {
	if nextDose == nil {
		return nil
	}

	days := today.DaysUntil(*nextDose)
	return &days
}
