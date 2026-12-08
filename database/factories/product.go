package factories

import (
	"strings"

	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// Product crea un producto inventariable de ejemplo
// El estado de servicio cambia las reglas para probar consultas y examenes
var Product = factory.New(func(fake *factory.Faker) models.Product {
	purchase := int64(fake.Number(5000, 100000))
	sale := purchase + int64(fake.Number(2000, 50000))

	return models.Product{
		SKU:           strings.ToUpper(fake.Unique().Alphanumeric(8)),
		Name:          strings.ToUpper(fake.Words(3)),
		Kind:          models.ProductKindProducto,
		Category:      models.ProductCategoryMedicamento,
		Unit:          models.ProductUnitUnidad,
		PurchasePrice: &purchase,
		SalePrice:     &sale,
		TaxType:       models.TaxGravado,
		TaxRate:       19,
		TrackStock:    true,
		CurrentStock:  numeric.FromInt(int64(fake.Number(1, 50))),
		MinimumStock:  numeric.FromInt(3),
		IsActive:      true,
	}
})

func ServiceProduct(_ *factory.Faker, product *models.Product) {
	sale := int64(50000)
	product.Kind = models.ProductKindServicio
	product.Category = models.ProductCategoryConsulta
	product.Unit = models.ProductUnitSesion
	product.PurchasePrice = nil
	product.SalePrice = &sale
	product.TaxType = models.TaxExento
	product.TaxRate = 0
	product.TrackStock = false
	product.CurrentStock = numeric.Decimal{}
	product.MinimumStock = numeric.Decimal{}
}

func InactiveProduct(_ *factory.Faker, product *models.Product) {
	product.IsActive = false
}

func LowStockProduct(_ *factory.Faker, product *models.Product) {
	product.CurrentStock = numeric.FromInt(1)
	product.MinimumStock = numeric.FromInt(5)
}
