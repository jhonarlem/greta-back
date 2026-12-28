package seeders

import (
	"fmt"

	"app/models"
)

func extraPaymentReference(method models.PaymentMethod, number int) string {
	prefix := "OTR"
	switch method {
	case models.PaymentTransferencia:
		prefix = "TRF"
	case models.PaymentTarjeta:
		prefix = "AUTH"
	case models.PaymentNequi:
		prefix = "NEQ"
	case models.PaymentDaviplata:
		prefix = "DVP"
	}
	return fmt.Sprintf("%s-EXT-%03d", prefix, number)
}

func seedExtraSalesBatch2() []seedSale {
	buyers := []string{
		"1045123001", "1045123002", "1045123003", "1045123004", "1045123005", "1045123006",
		"1045123007", "1045123008", "1045123009", "1045123010", "1045123011", "1045123012",
		"1056789001", "1056789002", "1056789003", "1056789004", "1056789005", "1056789006",
	}
	serviceSKUs := []string{
		productSKU(293), productSKU(294), productSKU(295), productSKU(296),
		productSKU(297), productSKU(298), productSKU(299), productSKU(300),
		productSKU(301), productSKU(302), productSKU(303), productSKU(304),
		productSKU(305), productSKU(306), productSKU(307), productSKU(308),
		productSKU(309), productSKU(310), productSKU(311), productSKU(312),
		productSKU(313), productSKU(314), productSKU(315), productSKU(316),
		productSKU(317), productSKU(318), productSKU(319), productSKU(320),
		productSKU(321), productSKU(322), productSKU(323), productSKU(324),
	}
	productSKUs := []string{
		productSKU(235), productSKU(236), productSKU(237), productSKU(238),
		productSKU(239), productSKU(240), productSKU(241), productSKU(242),
		productSKU(247), productSKU(248), productSKU(249), productSKU(250),
		productSKU(259), productSKU(260), productSKU(261), productSKU(262),
		productSKU(273), productSKU(274), productSKU(275), productSKU(276),
		productSKU(285), productSKU(286), productSKU(287), productSKU(288),
		productSKU(200), productSKU(201), productSKU(209), productSKU(210),
	}
	methods := []models.PaymentMethod{
		models.PaymentEfectivo,
		models.PaymentTarjeta,
		models.PaymentTransferencia,
		models.PaymentNequi,
		models.PaymentDaviplata,
		models.PaymentEfectivo,
	}

	rows := make([]seedSale, 0, 34)
	for index := 0; index < 34; index++ {
		document := buyers[index%len(buyers)]
		if index%7 == 6 {
			document = ""
		}
		method := methods[index%len(methods)]
		reference := ""
		if method != models.PaymentEfectivo {
			reference = extraPaymentReference(method, 35+index)
		}

		items := []seedSaleItem{
			extraSaleItem(serviceSKUs[index%len(serviceSKUs)], 1, 0),
		}
		if index%2 == 0 {
			items = append(items, extraSaleItem(productSKUs[(index/2)%len(productSKUs)], 1, 0))
		}

		status := models.SalePagado
		if index == 16 || index == 21 || index == 30 {
			status = models.SaleAnulado
		}
		electronic := index%6 == 0

		rows = append(rows, extraSale(
			fmt.Sprintf("SEMILLA VENTA %03d", 35+index),
			document,
			26+index,
			status,
			electronic,
			method,
			reference,
			items...,
		))
	}
	return rows
}
