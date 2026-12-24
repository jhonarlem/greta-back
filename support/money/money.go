package money

import "math"

// Round redondea un valor monetario a dos decimales (centavos).
func Round(value float64) float64 {
	if value == 0 {
		return 0
	}

	return math.Round(value*100) / 100
}

// Equal compara dos montos permitiendo la precision de dos decimales.
func Equal(left, right float64) bool {
	return math.Abs(left-right) < 0.005
}

// SubClamp resta dos montos y evita resultados negativos por redondeo.
func SubClamp(left, right float64) float64 {
	value := Round(left - right)
	if value < 0 {
		return 0
	}

	return value
}
