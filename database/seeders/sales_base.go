package seeders

import (
	"go.laravel.com/numeric"

	"app/models"
)

// baseSales conserva las diez ventas historicas del seeder original.
func baseSales() []seedSale {
	received30 := 50000.0
	received120 := 150000.0
	received20 := 25000.0
	received50 := 50000.0
	auth1 := "AUTH-0001"
	auth2 := "AUTH-0002"
	auth3 := "AUTH-0003"
	trf1 := "TRF-0001"
	trf2 := "TRF-0002"
	trf3 := "TRF-0003"
	trf4 := "TRF-0004"

	return []seedSale{
		{
			PetName:     "LUNA",
			ConsultedAt: preventiveConsultationTime(2026, 11, 5, 14, 30),
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 30000, Received: &received30},
			},
			Status: models.SalePagado,
		},
		{
			PetName:     "MICHI",
			ConsultedAt: preventiveConsultationTime(2026, 4, 18, 16, 0),
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 38000, Reference: &auth1},
			},
			Status: models.SalePagado,
		},
		{
			PetName:     "LUNA",
			ConsultedAt: preventiveConsultationTime(2026, 3, 10, 14, 0),
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 12000, Reference: &trf1},
			},
			Status:     models.SaleAnulado,
			VoidReason: "PRUEBA DE ANULACION",
		},
		{
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: skuAlimentoAdulto15, Quantity: numeric.MustParse("1.00"), Discount: 5000},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 120000, Received: &received120},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: skuArenaGato10, Quantity: numeric.MustParse("2.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 76000, Reference: &trf2},
			},
			Status: models.SalePagado,
		},
		{
			Customer:     "FINAL",
			IsElectronic: true,
			Items: []seedSaleItem{
				{SKU: skuCollarAntipulgas, Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 35000, Reference: &auth2},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "FINAL",
			Items: []seedSaleItem{
				{SKU: skuJugueteMordedor, Quantity: numeric.MustParse("2.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 20000, Received: &received20},
				{Method: models.PaymentTransferencia, Amount: 24000, Reference: &trf3},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: skuCorreaArnes, Quantity: numeric.MustParse("1.00"), Discount: 5000},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentEfectivo, Amount: 50000, Received: &received50},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "FINAL",
			Items: []seedSaleItem{
				{SKU: skuShampooAntipulgas, Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTransferencia, Amount: 28000, Reference: &trf4},
			},
			Status: models.SalePagado,
		},
		{
			Customer: "OWNER",
			Items: []seedSaleItem{
				{SKU: skuConsultaGeneral, Quantity: numeric.MustParse("1.00")},
				{SKU: skuAlcohol500, Quantity: numeric.MustParse("1.00")},
			},
			Payments: []seedSalePayment{
				{Method: models.PaymentTarjeta, Amount: 59000, Reference: &auth3},
			},
			Status: models.SalePagado,
		},
	}
}
