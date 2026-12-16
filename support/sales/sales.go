package sales

import (
	"fmt"
	"math"
	"strings"
	"uuid"

	"go.laravel.com/numeric"

	"app/models"
)

// LineTotals separa bruto descuento base IVA y total de una linea
// Los precios de los productos ya incluyen IVA, entonces la base se despeja
type LineTotals struct {
	Gross    int64
	Discount int64
	Base     int64
	Tax      int64
	Total    int64
}

// Line calcula el total de una linea con descuento e IVA incluido
func Line(
	quantity numeric.Decimal,
	unitPrice int64,
	discount int64,
	taxType models.TaxType,
	taxRate int,
	taxResponsible bool,
) LineTotals {
	gross := int64(math.Round(quantity.Float64() * float64(unitPrice)))
	if gross < 0 {
		gross = 0
	}
	if discount < 0 {
		discount = 0
	}
	if discount > gross {
		discount = gross
	}

	total := gross - discount
	if !taxResponsible || taxType != models.TaxGravado || taxRate <= 0 {
		return LineTotals{Gross: gross, Discount: discount, Base: total, Tax: 0, Total: total}
	}

	tax := int64(math.Round(float64(total) * float64(taxRate) / float64(100+taxRate)))

	return LineTotals{
		Gross:    gross,
		Discount: discount,
		Base:     total - tax,
		Tax:      tax,
		Total:    total,
	}
}

// DiscountRate devuelve el porcentaje del descuento con dos decimales
func DiscountRate(gross, discount int64) numeric.Decimal {
	if gross <= 0 {
		return numeric.Decimal{}
	}

	rate := float64(discount) / float64(gross) * 100
	rate = math.Round(rate*100) / 100

	return numeric.MustParse(fmt.Sprintf("%.2f", rate))
}

// Consecutive arma el consecutivo interno de la venta
// Los prefijos y rangos de la DIAN los gestiona Factus en las facturas electronicas
func Consecutive(isElectronic bool, number int) string {
	prefix := "POS"
	if isElectronic {
		prefix = "FE"
	}

	return fmt.Sprintf("%s-%04d", prefix, number)
}

// ReturnConsecutive arma el consecutivo interno de la devolucion
func ReturnConsecutive(number int) string {
	return fmt.Sprintf("NC-%04d", number)
}

// CreditNoteReference arma el codigo unico de la nota credito electronica
func CreditNoteReference(id uuid.UUID) string {
	value := strings.ReplaceAll(id.String(), "-", "")
	if len(value) > 12 {
		value = value[len(value)-12:]
	}

	return "NC-" + value
}
