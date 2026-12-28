package seeders

import (
	"fmt"

	"go.laravel.com/numeric"

	"app/models"
)

func extraSaleItem(sku string, quantity float64, discount float64) seedSaleItem {
	return seedSaleItem{
		SKU:      sku,
		Quantity: numeric.MustParse(fmt.Sprintf("%.2f", quantity)),
		Discount: discount,
	}
}

func extraSale(
	key, customerDocument string,
	daysAgo int,
	status models.SaleStatus,
	electronic bool,
	method models.PaymentMethod,
	reference string,
	items ...seedSaleItem,
) seedSale {
	payment := seedSalePayment{Method: method, Amount: 0}
	if reference != "" {
		payment.Reference = seedPtr(reference)
	}
	sale := seedSale{
		NoteKey:          key,
		CustomerDocument: customerDocument,
		CreatedDaysAgo:   daysAgo,
		IsElectronic:     electronic,
		Items:            items,
		Payments:         []seedSalePayment{payment},
		Status:           status,
	}
	if customerDocument == "" {
		sale.Customer = "FINAL"
	}
	if status == models.SaleAnulado {
		sale.VoidReason = "VENTA ANULADA POR SOLICITUD DEL CLIENTE"
	}
	return sale
}

func seedExtraSales() []seedSale {
	base := []seedSale{
		extraSale("SEMILLA VENTA 011", "1032456789", 0, models.SalePagado, false, models.PaymentTarjeta, "AUTH-EXT-001",
			extraSaleItem(skuBanoPeluqueria, 1, 0),
		),
		extraSale("SEMILLA VENTA 012", "1032456790", 1, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuConsultaEspecializada, 1, 0),
			extraSaleItem(skuCepilloDental, 1, 0),
		),
		extraSale("SEMILLA VENTA 013", "1032456791", 2, models.SalePagado, false, models.PaymentTransferencia, "TRF-EXT-002",
			extraSaleItem(skuBanoMedicado, 1, 0),
			extraSaleItem(skuCorteUnas, 1, 0),
		),
		extraSale("SEMILLA VENTA 014", "1032456792", 3, models.SalePagado, true, models.PaymentTarjeta, "AUTH-EXT-003",
			extraSaleItem(skuEsterilizacionCaninaMacho, 1, 0),
		),
		extraSale("SEMILLA VENTA 015", "1032456793", 4, models.SalePagado, false, models.PaymentNequi, "NEQ-EXT-004",
			extraSaleItem(skuBanoTerapeutico, 1, 0),
			extraSaleItem(skuCortePeloPequeno, 1, 0),
		),
		extraSale("SEMILLA VENTA 016", "1032456794", 5, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuCortePeloGrande, 1, 0),
			extraSaleItem(skuSnacksPerro, 1, 0),
		),
		extraSale("SEMILLA VENTA 017", "1032456795", 6, models.SalePagado, false, models.PaymentDaviplata, "DVP-EXT-006",
			extraSaleItem(skuEsterilizacionFelinaHembra, 1, 0),
		),
		extraSale("SEMILLA VENTA 018", "1032456796", 7, models.SalePagado, false, models.PaymentTarjeta, "AUTH-EXT-007",
			extraSaleItem(skuConsultaGeneral, 1, 0),
			extraSaleItem(skuVacunacion, 1, 0),
		),
		extraSale("SEMILLA VENTA 019", "1032456797", 8, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuPeinado, 1, 0),
			extraSaleItem(skuPerfumeMascotas, 1, 0),
		),
		extraSale("SEMILLA VENTA 020", "1032456798", 9, models.SalePagado, false, models.PaymentTransferencia, "TRF-EXT-008",
			extraSaleItem(skuConsultaFelinos, 1, 0),
			extraSaleItem(skuCuadroHematico, 1, 0),
		),
		extraSale("SEMILLA VENTA 021", "36123456", 10, models.SalePagado, false, models.PaymentNequi, "NEQ-EXT-009",
			extraSaleItem(skuLimpiezaDental, 1, 0),
		),
		extraSale("SEMILLA VENTA 022", "16543210", 11, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuGuarderia, 1, 0),
			extraSaleItem(skuSnacksGato, 1, 0),
		),
		extraSale("SEMILLA VENTA 023", "52987654", 12, models.SalePagado, false, models.PaymentTarjeta, "AUTH-EXT-010",
			extraSaleItem(skuAdiestramiento, 1, 0),
		),
		extraSale("SEMILLA VENTA 024", "80321456", 13, models.SalePagado, false, models.PaymentTransferencia, "TRF-EXT-011",
			extraSaleItem(skuCremacion, 1, 0),
		),
		extraSale("SEMILLA VENTA 025", "1012345678", 14, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuConsultaEspecializada, 1, 0),
			extraSaleItem(skuEspumaBano, 1, 0),
		),
		extraSale("SEMILLA VENTA 026", "1032456789", 15, models.SalePagado, true, models.PaymentEfectivo, "",
			extraSaleItem(skuAlimentoHipoalergenico, 1, 0),
			extraSaleItem(skuAlimentoRenal, 1, 0),
		),
		extraSale("SEMILLA VENTA 027", "1032456790", 16, models.SaleAnulado, false, models.PaymentTransferencia, "TRF-EXT-013",
			extraSaleItem(skuRadiografia, 1, 0),
		),
		extraSale("SEMILLA VENTA 028", "1032456791", 18, models.SalePagado, false, models.PaymentTarjeta, "AUTH-EXT-014",
			extraSaleItem(skuPerfilBioquimico, 1, 0),
			extraSaleItem(skuCuadroHematico, 1, 0),
		),
		extraSale("SEMILLA VENTA 029", "1032456792", 20, models.SalePagado, true, models.PaymentEfectivo, "",
			extraSaleItem(skuEsterilizacionCaninaHembra, 1, 0),
		),
		extraSale("SEMILLA VENTA 030", "1032456793", 22, models.SalePagado, false, models.PaymentTransferencia, "TRF-EXT-016",
			extraSaleItem(skuEcografia, 1, 0),
		),
		extraSale("SEMILLA VENTA 031", "1032456794", 24, models.SalePagado, false, models.PaymentNequi, "NEQ-EXT-017",
			extraSaleItem(skuVacunacion, 1, 0),
			extraSaleItem(skuDesparasitacion, 1, 0),
		),
		extraSale("SEMILLA VENTA 032", "1032456795", 25, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuFipronil, 2, 3000),
			extraSaleItem(skuPrazicantel, 1, 0),
		),
		extraSale("SEMILLA VENTA 033", "", 1, models.SalePagado, false, models.PaymentEfectivo, "",
			extraSaleItem(skuToallitas, 1, 0),
			extraSaleItem(skuCepilloDental, 1, 0),
		),
		extraSale("SEMILLA VENTA 034", "", 2, models.SalePagado, false, models.PaymentTarjeta, "AUTH-EXT-019",
			extraSaleItem(skuAlimentoConejo, 1, 0),
			extraSaleItem(skuAlimentoAves, 1, 0),
		),
	}
	return append(base, seedExtraSalesBatch2()...)
}
