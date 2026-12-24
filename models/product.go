package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

// ProductKind separa lo fisico de los servicios que tambien se cobran
type ProductKind string

const (
	ProductKindProducto ProductKind = "producto"
	ProductKindServicio ProductKind = "servicio"
)

// ProductCategory agrupa productos y servicios sin mezclar sus categorias
type ProductCategory string

const (
	ProductCategoryMedicamento   ProductCategory = "medicamento"
	ProductCategoryAlimento      ProductCategory = "alimento"
	ProductCategoryAccesorio     ProductCategory = "accesorio"
	ProductCategoryHigiene       ProductCategory = "higiene"
	ProductCategoryInsumo        ProductCategory = "insumo"
	ProductCategoryOtro          ProductCategory = "otro"
	ProductCategoryConsulta      ProductCategory = "consulta"
	ProductCategoryExamen        ProductCategory = "examen"
	ProductCategoryProcedimiento ProductCategory = "procedimiento"
	ProductCategoryOtroServicio  ProductCategory = "otro_servicio"
)

type ProductUnit string

const (
	ProductUnitUnidad ProductUnit = "unidad"
	ProductUnitCaja   ProductUnit = "caja"
	ProductUnitFrasco ProductUnit = "frasco"
	ProductUnitBolsa  ProductUnit = "bolsa"
	ProductUnitKilo   ProductUnit = "kilo"
	ProductUnitLitro  ProductUnit = "litro"
	ProductUnitDosis  ProductUnit = "dosis"
	ProductUnitSesion ProductUnit = "sesion"
)

// TaxType distingue exento excluido y gravado
// Los medicamentos veterinarios excluidos se reportan a Factus con is_excluded
type TaxType string

const (
	TaxExento   TaxType = "exento"
	TaxExcluido TaxType = "excluido"
	TaxGravado  TaxType = "gravado"
)

// Product es lo que se vende o se usa en la clinica
// PurchasePrice y SalePrice guardan precios con dos decimales en pesos con IVA incluido
// TrackStock dice si lleva inventario y MinimumStock dispara el aviso de stock bajo
type Product struct {
	ID            uuid.UUID       `json:"id"`
	SKU           string          `json:"sku"`
	Name          string          `json:"name"`
	Description   *string         `json:"description"`
	Kind          ProductKind     `json:"kind"`
	Category      ProductCategory `json:"category"`
	Unit          ProductUnit     `json:"unit"`
	PurchasePrice *float64        `json:"purchase_price"`
	SalePrice     *float64        `json:"sale_price"`
	TaxType       TaxType         `json:"tax_type"`
	TaxRate       int             `json:"tax_rate"`
	TrackStock    bool            `json:"track_stock"`
	CurrentStock  numeric.Decimal `json:"current_stock"`
	MinimumStock  numeric.Decimal `json:"minimum_stock"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (Product) TableName() string {
	return "products"
}
