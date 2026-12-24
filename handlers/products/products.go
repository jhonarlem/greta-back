package products

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
)

type IndexRequest struct {
	Kind     string `json:"kind"`
	Category string `json:"category"`
	Active   *bool  `json:"active"`
	LowStock *bool  `json:"low_stock"`
	Search   string `json:"search"`
}

type StoreRequest struct {
	SKU           string                 `json:"sku" transform:"uppercase"`
	Name          string                 `json:"name" transform:"uppercase"`
	Description   *string                `json:"description" transform:"uppercase"`
	Kind          models.ProductKind     `json:"kind"`
	Category      models.ProductCategory `json:"category"`
	Unit          models.ProductUnit     `json:"unit"`
	PurchasePrice *float64               `json:"purchase_price"`
	SalePrice     *float64               `json:"sale_price"`
	TaxType       models.TaxType         `json:"tax_type"`
	TaxRate       int                    `json:"tax_rate"`
	TrackStock    bool                   `json:"track_stock"`
	CurrentStock  numeric.Decimal        `json:"current_stock"`
	MinimumStock  numeric.Decimal        `json:"minimum_stock"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SKU,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.Product]("sku").Message(mensajes.SKUDuplicado),
		).Label("código de barras"),
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Description, rule.Max(2000).Message(mensajes.Maximo)).Label("descripción"),
		rule.Field(&f.Kind,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.ProductKindProducto, models.ProductKindServicio).Message(mensajes.TipoProductoInvalido),
		).Label("tipo"),
		rule.Field(&f.Category,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.ProductCategoryMedicamento,
				models.ProductCategoryAlimento,
				models.ProductCategoryAccesorio,
				models.ProductCategoryHigiene,
				models.ProductCategoryInsumo,
				models.ProductCategoryOtro,
				models.ProductCategoryConsulta,
				models.ProductCategoryExamen,
				models.ProductCategoryProcedimiento,
				models.ProductCategoryOtroServicio,
			).Message(mensajes.CategoriaInvalida),
		).Label("categoría"),
		rule.Field(&f.Unit,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.ProductUnitUnidad,
				models.ProductUnitCaja,
				models.ProductUnitFrasco,
				models.ProductUnitBolsa,
				models.ProductUnitKilo,
				models.ProductUnitLitro,
				models.ProductUnitDosis,
				models.ProductUnitSesion,
			).Message(mensajes.UnidadInvalida),
		).Label("unidad"),
		rule.Field(&f.PurchasePrice,
			rule.DecimalBetween(0, 2).Message(mensajes.PrecioDecimales),
			rule.Min(0).Message(mensajes.PrecioNegativo),
		).Invalid(mensajes.PrecioInvalido).Label("precio de compra"),
		rule.Field(&f.SalePrice,
			rule.DecimalBetween(0, 2).Message(mensajes.PrecioDecimales),
			rule.Min(0).Message(mensajes.PrecioNegativo),
		).Invalid(mensajes.PrecioInvalido).Label("precio de venta"),
		rule.Field(&f.TaxType,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.TaxExento, models.TaxExcluido, models.TaxGravado).Message(mensajes.TipoIvaInvalido),
		).Label("tipo de IVA"),
		rule.Field(&f.TaxRate,
			rule.Min(0).Message(mensajes.TarifaInvalida),
			rule.Max(100).Message(mensajes.TarifaInvalida),
		).Invalid(mensajes.TarifaEntera).Label("tarifa de IVA"),
		rule.Field(&f.TrackStock).Invalid(mensajes.BooleanoInvalido).Label("inventariable"),
		rule.Field(&f.CurrentStock,
			rule.DecimalBetween(0, 2).Message(mensajes.StockDecimales),
			rule.Min(0).Message(mensajes.StockNegativo),
		).Invalid(mensajes.StockNumero).Label("stock actual"),
		rule.Field(&f.MinimumStock,
			rule.DecimalBetween(0, 2).Message(mensajes.StockDecimales),
			rule.Min(0).Message(mensajes.StockNegativo),
		).Invalid(mensajes.StockNumero).Label("stock mínimo"),
	)
}

type UpdateRequest struct {
	SKU           validation.Sometimes[string]                 `json:"sku" transform:"uppercase"`
	Name          validation.Sometimes[string]                 `json:"name" transform:"uppercase"`
	Description   validation.Sometimes[*string]                `json:"description" transform:"uppercase"`
	Kind          validation.Sometimes[models.ProductKind]     `json:"kind"`
	Category      validation.Sometimes[models.ProductCategory] `json:"category"`
	Unit          validation.Sometimes[models.ProductUnit]     `json:"unit"`
	PurchasePrice validation.Sometimes[*float64]               `json:"purchase_price"`
	SalePrice     validation.Sometimes[*float64]               `json:"sale_price"`
	TaxType       validation.Sometimes[models.TaxType]         `json:"tax_type"`
	TaxRate       validation.Sometimes[int]                    `json:"tax_rate"`
	TrackStock    validation.Sometimes[bool]                   `json:"track_stock"`
	CurrentStock  validation.Sometimes[numeric.Decimal]        `json:"current_stock"`
	MinimumStock  validation.Sometimes[numeric.Decimal]        `json:"minimum_stock"`
	IsActive      validation.Sometimes[bool]                   `json:"is_active"`

	product *models.Product
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SKU,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
			model.Unique[models.Product]("sku").Ignore(f.product).Message(mensajes.SKUDuplicado),
		).Label("código de barras"),
		rule.Field(&f.Name,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre"),
		rule.Field(&f.Description, rule.Max(2000).Message(mensajes.Maximo)).Label("descripción"),
		rule.Field(&f.Kind,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.ProductKindProducto, models.ProductKindServicio).Message(mensajes.TipoProductoInvalido),
		).Label("tipo"),
		rule.Field(&f.Category,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.ProductCategoryMedicamento,
				models.ProductCategoryAlimento,
				models.ProductCategoryAccesorio,
				models.ProductCategoryHigiene,
				models.ProductCategoryInsumo,
				models.ProductCategoryOtro,
				models.ProductCategoryConsulta,
				models.ProductCategoryExamen,
				models.ProductCategoryProcedimiento,
				models.ProductCategoryOtroServicio,
			).Message(mensajes.CategoriaInvalida),
		).Label("categoría"),
		rule.Field(&f.Unit,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.ProductUnitUnidad,
				models.ProductUnitCaja,
				models.ProductUnitFrasco,
				models.ProductUnitBolsa,
				models.ProductUnitKilo,
				models.ProductUnitLitro,
				models.ProductUnitDosis,
				models.ProductUnitSesion,
			).Message(mensajes.UnidadInvalida),
		).Label("unidad"),
		rule.Field(&f.PurchasePrice,
			rule.DecimalBetween(0, 2).Message(mensajes.PrecioDecimales),
			rule.Min(0).Message(mensajes.PrecioNegativo),
		).Invalid(mensajes.PrecioInvalido).Label("precio de compra"),
		rule.Field(&f.SalePrice,
			rule.DecimalBetween(0, 2).Message(mensajes.PrecioDecimales),
			rule.Min(0).Message(mensajes.PrecioNegativo),
		).Invalid(mensajes.PrecioInvalido).Label("precio de venta"),
		rule.Field(&f.TaxType,
			rule.Required.Message(mensajes.Requerido),
			rule.In(models.TaxExento, models.TaxExcluido, models.TaxGravado).Message(mensajes.TipoIvaInvalido),
		).Label("tipo de IVA"),
		rule.Field(&f.TaxRate,
			rule.Min(0).Message(mensajes.TarifaInvalida),
			rule.Max(100).Message(mensajes.TarifaInvalida),
		).Invalid(mensajes.TarifaEntera).Label("tarifa de IVA"),
		rule.Field(&f.TrackStock).Invalid(mensajes.BooleanoInvalido).Label("inventariable"),
		rule.Field(&f.CurrentStock,
			rule.DecimalBetween(0, 2).Message(mensajes.StockDecimales),
			rule.Min(0).Message(mensajes.StockNegativo),
		).Invalid(mensajes.StockNumero).Label("stock actual"),
		rule.Field(&f.MinimumStock,
			rule.DecimalBetween(0, 2).Message(mensajes.StockDecimales),
			rule.Min(0).Message(mensajes.StockNegativo),
		).Invalid(mensajes.StockNumero).Label("stock mínimo"),
		rule.Field(&f.IsActive).Invalid(mensajes.BooleanoInvalido).Label("activo"),
	)
}

type productResponse struct {
	ID            uuid.UUID              `json:"id"`
	SKU           string                 `json:"sku"`
	Name          string                 `json:"name"`
	Description   *string                `json:"description"`
	Kind          models.ProductKind     `json:"kind"`
	Category      models.ProductCategory `json:"category"`
	Unit          models.ProductUnit     `json:"unit"`
	PurchasePrice *float64               `json:"purchase_price"`
	SalePrice     *float64               `json:"sale_price"`
	TaxType       models.TaxType         `json:"tax_type"`
	TaxRate       int                    `json:"tax_rate"`
	TrackStock    bool                   `json:"track_stock"`
	CurrentStock  numeric.Decimal        `json:"current_stock"`
	MinimumStock  numeric.Decimal        `json:"minimum_stock"`
	IsLowStock    bool                   `json:"is_low_stock"`
	IsActive      bool                   `json:"is_active"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

func toResponse(product models.Product) productResponse {
	return productResponse{
		ID:            product.ID,
		SKU:           product.SKU,
		Name:          product.Name,
		Description:   product.Description,
		Kind:          product.Kind,
		Category:      product.Category,
		Unit:          product.Unit,
		PurchasePrice: product.PurchasePrice,
		SalePrice:     product.SalePrice,
		TaxType:       product.TaxType,
		TaxRate:       product.TaxRate,
		TrackStock:    product.TrackStock,
		CurrentStock:  product.CurrentStock,
		MinimumStock:  product.MinimumStock,
		IsLowStock:    product.TrackStock && product.CurrentStock.Cmp(product.MinimumStock) <= 0,
		IsActive:      product.IsActive,
		CreatedAt:     product.CreatedAt,
		UpdatedAt:     product.UpdatedAt,
	}
}

// Index lista productos y servicios con filtros por tipo categoria y stock bajo
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnyProduct()); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Product]()

	if filters.Kind != "" {
		switch models.ProductKind(filters.Kind) {
		case models.ProductKindProducto, models.ProductKindServicio:
			query = query.WhereEq("kind", filters.Kind)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.TipoProductoInvalido)
		}
	}

	if filters.Category != "" {
		switch models.ProductCategory(filters.Category) {
		case models.ProductCategoryMedicamento,
			models.ProductCategoryAlimento,
			models.ProductCategoryAccesorio,
			models.ProductCategoryHigiene,
			models.ProductCategoryInsumo,
			models.ProductCategoryOtro,
			models.ProductCategoryConsulta,
			models.ProductCategoryExamen,
			models.ProductCategoryProcedimiento,
			models.ProductCategoryOtroServicio:
			query = query.WhereEq("category", filters.Category)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CategoriaInvalida)
		}
	}

	if filters.Active != nil {
		query = query.WhereEq("is_active", *filters.Active)
	}

	if filters.LowStock != nil && *filters.LowStock {
		query = query.WhereEq("track_stock", true).
			WhereColumn("current_stock", "<=", "minimum_stock")
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("sku", pattern, false).
				OrWhereLike("description", pattern, false)
		})
	}

	page, err := query.
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(toResponse))
}

func Show(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewProduct(&product)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(product)})
}

// Store crea un producto o servicio con las reglas de su tipo
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if fail := validateProductRules(
		form.Kind,
		form.Category,
		form.PurchasePrice,
		form.SalePrice,
		form.TaxType,
		form.TaxRate,
		form.TrackStock,
	); fail != nil {
		return fail
	}

	if err := auth.Authorize(r, policies.CreateProduct()); err != nil {
		return web.Fail(err)
	}

	currentStock := form.CurrentStock
	minimumStock := form.MinimumStock
	if !form.TrackStock {
		currentStock = numeric.Decimal{}
		minimumStock = numeric.Decimal{}
	}

	product := models.Product{
		SKU:           form.SKU,
		Name:          form.Name,
		Description:   form.Description,
		Kind:          form.Kind,
		Category:      form.Category,
		Unit:          form.Unit,
		PurchasePrice: form.PurchasePrice,
		SalePrice:     form.SalePrice,
		TaxType:       form.TaxType,
		TaxRate:       form.TaxRate,
		TrackStock:    form.TrackStock,
		CurrentStock:  currentStock,
		MinimumStock:  minimumStock,
		IsActive:      true,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(product)}).WithStatus(http.StatusCreated)
}

// Update cambia solo los campos que llegan y vuelve a validar las reglas del tipo
func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateProduct(&product)); err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{product: &product}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	kind := product.Kind
	if form.Kind.Present {
		kind = form.Kind.Value
	}
	category := product.Category
	if form.Category.Present {
		category = form.Category.Value
	}
	purchasePrice := product.PurchasePrice
	if form.PurchasePrice.Present {
		purchasePrice = form.PurchasePrice.Value
	}
	salePrice := product.SalePrice
	if form.SalePrice.Present {
		salePrice = form.SalePrice.Value
	}
	taxType := product.TaxType
	if form.TaxType.Present {
		taxType = form.TaxType.Value
	}
	taxRate := product.TaxRate
	if form.TaxRate.Present {
		taxRate = form.TaxRate.Value
	}
	trackStock := product.TrackStock
	if form.TrackStock.Present {
		trackStock = form.TrackStock.Value
	}
	currentStock := product.CurrentStock
	if form.CurrentStock.Present {
		currentStock = form.CurrentStock.Value
	}
	minimumStock := product.MinimumStock
	if form.MinimumStock.Present {
		minimumStock = form.MinimumStock.Value
	}

	if fail := validateProductRules(kind, category, purchasePrice, salePrice, taxType, taxRate, trackStock); fail != nil {
		return fail
	}

	if !trackStock {
		currentStock = numeric.Decimal{}
		minimumStock = numeric.Decimal{}
	}

	err = model.Update(r, &product, db.Values{
		"sku":            form.SKU,
		"name":           form.Name,
		"description":    form.Description,
		"kind":           form.Kind,
		"category":       form.Category,
		"unit":           form.Unit,
		"purchase_price": form.PurchasePrice,
		"sale_price":     form.SalePrice,
		"tax_type":       form.TaxType,
		"tax_rate":       form.TaxRate,
		"track_stock":    form.TrackStock,
		"current_stock":  currentStock,
		"minimum_stock":  minimumStock,
		"is_active":      form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(product)})
}

// Destroy desactiva el producto sin borrarlo
func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteProduct(&product)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &product, db.Values{"is_active": false}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func validateProductRules(
	kind models.ProductKind,
	category models.ProductCategory,
	purchasePrice *float64,
	salePrice *float64,
	taxType models.TaxType,
	taxRate int,
	trackStock bool,
) *web.Response {
	if kind == models.ProductKindProducto {
		switch category {
		case models.ProductCategoryMedicamento,
			models.ProductCategoryAlimento,
			models.ProductCategoryAccesorio,
			models.ProductCategoryHigiene,
			models.ProductCategoryInsumo,
			models.ProductCategoryOtro:
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CategoriaProductoInvalida)
		}
		if purchasePrice == nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoSinCompra)
		}
	}

	if kind == models.ProductKindServicio {
		switch category {
		case models.ProductCategoryConsulta,
			models.ProductCategoryExamen,
			models.ProductCategoryProcedimiento,
			models.ProductCategoryOtroServicio:
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CategoriaServicioInvalida)
		}
		if trackStock {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ServicioSinInventario)
		}
		if purchasePrice != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ServicioSinCompra)
		}
		if salePrice == nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ServicioSinVenta)
		}
	}

	if (taxType == models.TaxExento || taxType == models.TaxExcluido) && taxRate != 0 {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.ExentoConIva)
	}

	return nil
}
