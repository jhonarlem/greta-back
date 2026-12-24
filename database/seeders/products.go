package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func productPrice(value float64) *float64 {
	return &value
}

// Products deja un catalogo de veterinaria con productos y servicios
// Se puede correr varias veces porque busca por SKU
func products(ctx context.Context) error {
	seed := []struct {
		SKU           string
		Name          string
		Description   string
		Kind          models.ProductKind
		Category      models.ProductCategory
		Unit          models.ProductUnit
		PurchasePrice *float64
		SalePrice     *float64
		TaxType       models.TaxType
		TaxRate       int
		TrackStock    bool
		CurrentStock  int64
		MinimumStock  int64
	}{
		{
			SKU: "VAC-ANTIRRABICA", Name: "VACUNA ANTIRRABICA", Description: "VACUNA ANTIRRABICA CANINA Y FELINA",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryMedicamento, Unit: models.ProductUnitDosis,
			PurchasePrice: productPrice(18000), SalePrice: productPrice(25000), TaxType: models.TaxExento, TaxRate: 0,
			TrackStock: true, CurrentStock: 10, MinimumStock: 3,
		},
		{
			SKU: "VAC-POLIVALENTE", Name: "VACUNA POLIVALENTE CANINA", Description: "VACUNA POLIVALENTE PARA PERROS",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryMedicamento, Unit: models.ProductUnitDosis,
			PurchasePrice: productPrice(22000), SalePrice: productPrice(30000), TaxType: models.TaxExento, TaxRate: 0,
			TrackStock: true, CurrentStock: 8, MinimumStock: 3,
		},
		{
			SKU: "DESP-CANINO", Name: "DESPARASITANTE CANINO", Description: "DESPARASITANTE INTERNO PARA PERROS",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryMedicamento, Unit: models.ProductUnitUnidad,
			PurchasePrice: productPrice(8000), SalePrice: productPrice(12000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 20, MinimumStock: 5,
		},
		{
			SKU: "AMOXICILINA", Name: "AMOXICILINA 250 MG", Description: "ANTIBIOTICO EN FRASCO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryMedicamento, Unit: models.ProductUnitFrasco,
			PurchasePrice: productPrice(25000), SalePrice: productPrice(38000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 1, MinimumStock: 2,
		},
		{
			SKU: "MELOXICAM", Name: "MELOXICAM 5 MG", Description: "ANTIINFLAMATORIO EN FRASCO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryMedicamento, Unit: models.ProductUnitFrasco,
			PurchasePrice: productPrice(18000), SalePrice: productPrice(28000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 4, MinimumStock: 2,
		},
		{
			SKU: "ALIMENTO-ADULTO-15", Name: "ALIMENTO ADULTO 15 KG", Description: "CONCENTRADO PARA PERRO ADULTO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryAlimento, Unit: models.ProductUnitBolsa,
			PurchasePrice: productPrice(95000), SalePrice: productPrice(125000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 12, MinimumStock: 3,
		},
		{
			SKU: "ALIMENTO-CACHORRO-10", Name: "ALIMENTO CACHORRO 10 KG", Description: "CONCENTRADO PARA CACHORRO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryAlimento, Unit: models.ProductUnitBolsa,
			PurchasePrice: productPrice(78000), SalePrice: productPrice(105000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 9, MinimumStock: 3,
		},
		{
			SKU: "ALIMENTO-GATO-7", Name: "ALIMENTO GATO 7.5 KG", Description: "CONCENTRADO PARA GATO ADULTO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryAlimento, Unit: models.ProductUnitBolsa,
			PurchasePrice: productPrice(82000), SalePrice: productPrice(110000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 7, MinimumStock: 2,
		},
		{
			SKU: "ARENA-GATO-10", Name: "ARENA PARA GATO 10 KG", Description: "ARENA AGLOMERANTE",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryHigiene, Unit: models.ProductUnitBolsa,
			PurchasePrice: productPrice(25000), SalePrice: productPrice(38000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 15, MinimumStock: 4,
		},
		{
			SKU: "SHAMPOO-ANTIPULGAS", Name: "SHAMPOO ANTIPULGAS", Description: "SHAMPOO MEDICADO 500 ML",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryHigiene, Unit: models.ProductUnitFrasco,
			PurchasePrice: productPrice(18000), SalePrice: productPrice(28000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 10, MinimumStock: 3,
		},
		{
			SKU: "COLLAR-ANTIPULGAS", Name: "COLLAR ANTIPULGAS", Description: "COLLAR PREVENTIVO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryAccesorio, Unit: models.ProductUnitUnidad,
			PurchasePrice: productPrice(22000), SalePrice: productPrice(35000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 6, MinimumStock: 2,
		},
		{
			SKU: "JUGUETE-MORDEDOR", Name: "JUGUETE MORDEDOR", Description: "JUGUETE DE CAUCHO PARA PERRO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryAccesorio, Unit: models.ProductUnitUnidad,
			PurchasePrice: productPrice(12000), SalePrice: productPrice(22000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 14, MinimumStock: 4,
		},
		{
			SKU: "CORREA-ARNES", Name: "CORREA CON ARNES", Description: "ARNES AJUSTABLE PARA PERRO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryAccesorio, Unit: models.ProductUnitUnidad,
			PurchasePrice: productPrice(35000), SalePrice: productPrice(55000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 5, MinimumStock: 2,
		},
		{
			SKU: "JERINGA-5ML", Name: "JERINGA 5 ML", Description: "CAJA DE JERINGAS DESECHABLES",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryInsumo, Unit: models.ProductUnitCaja,
			PurchasePrice: productPrice(15000), SalePrice: nil, TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 20, MinimumStock: 5,
		},
		{
			SKU: "GASA-ESTERIL", Name: "GASA ESTERIL", Description: "CAJA DE GASAS ESTERILES",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryInsumo, Unit: models.ProductUnitCaja,
			PurchasePrice: productPrice(8000), SalePrice: nil, TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 25, MinimumStock: 5,
		},
		{
			SKU: "GUANTES-EXAMEN", Name: "GUANTES DE EXAMEN", Description: "CAJA DE GUANTES DESECHABLES",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryInsumo, Unit: models.ProductUnitCaja,
			PurchasePrice: productPrice(20000), SalePrice: nil, TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 18, MinimumStock: 5,
		},
		{
			SKU: "ALCOHOL-500", Name: "ALCOHOL 500 ML", Description: "ALCOHOL ANTISEPTICO",
			Kind: models.ProductKindProducto, Category: models.ProductCategoryInsumo, Unit: models.ProductUnitFrasco,
			PurchasePrice: productPrice(6000), SalePrice: productPrice(9000), TaxType: models.TaxGravado, TaxRate: 19,
			TrackStock: true, CurrentStock: 30, MinimumStock: 10,
		},
		{
			SKU: "CONSULTA-GENERAL", Name: "CONSULTA GENERAL", Description: "CONSULTA MEDICA GENERAL",
			Kind: models.ProductKindServicio, Category: models.ProductCategoryConsulta, Unit: models.ProductUnitSesion,
			PurchasePrice: nil, SalePrice: productPrice(50000), TaxType: models.TaxExento, TaxRate: 0,
			TrackStock: false,
		},
		{
			SKU: "CONSULTA-ESPECIALIZADA", Name: "CONSULTA ESPECIALIZADA", Description: "CONSULTA CON ESPECIALISTA",
			Kind: models.ProductKindServicio, Category: models.ProductCategoryConsulta, Unit: models.ProductUnitSesion,
			PurchasePrice: nil, SalePrice: productPrice(80000), TaxType: models.TaxExento, TaxRate: 0,
			TrackStock: false,
		},
		{
			SKU: "EXAMEN-LABORATORIO", Name: "EXAMEN DE LABORATORIO", Description: "TOMA DE MUESTRA Y ANALISIS",
			Kind: models.ProductKindServicio, Category: models.ProductCategoryExamen, Unit: models.ProductUnitSesion,
			PurchasePrice: nil, SalePrice: productPrice(60000), TaxType: models.TaxExento, TaxRate: 0,
			TrackStock: false,
		},
	}

	for _, item := range seed {
		description := item.Description
		_, _, err := model.FirstOrCreate[models.Product](ctx, db.Values{
			"sku": item.SKU,
		}, db.Values{
			"name":           item.Name,
			"description":    &description,
			"kind":           item.Kind,
			"category":       item.Category,
			"unit":           item.Unit,
			"purchase_price": item.PurchasePrice,
			"sale_price":     item.SalePrice,
			"tax_type":       item.TaxType,
			"tax_rate":       item.TaxRate,
			"track_stock":    item.TrackStock,
			"current_stock":  numeric.FromInt(item.CurrentStock),
			"minimum_stock":  numeric.FromInt(item.MinimumStock),
			"is_active":      true,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
