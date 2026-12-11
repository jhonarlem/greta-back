package actions

import (
	"context"
	"errors"
	"math"
	"sort"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/sales"
)

var (
	ErrSaleReturnVoided           = errors.New("sale return for voided sale")
	ErrSaleReturnAccepted         = errors.New("sale return for dian accepted sale")
	ErrSaleReturnNoItems          = errors.New("sale return without items")
	ErrSaleReturnItemNotFound     = errors.New("sale return item not found")
	ErrSaleReturnQuantity         = errors.New("sale return quantity invalid")
	ErrSaleReturnQuantityExceeded = errors.New("sale return quantity exceeded")
	ErrSaleReturnsExist           = errors.New("sale has returns")
)

type SaleReturnItemInput struct {
	SaleItemID uuid.UUID
	Quantity   numeric.Decimal
}

type saleReturnLine struct {
	SaleItemID   uuid.UUID
	Quantity     numeric.Decimal
	UnitPrice    int64
	Discount     int64
	DiscountRate numeric.Decimal
	TaxType      models.TaxType
	TaxRate      int
	BaseTotal    int64
	TaxTotal     int64
	Total        int64
}

type returnedLine struct {
	Quantity  numeric.Decimal
	Discount  int64
	BaseTotal int64
	TaxTotal  int64
	Total     int64
}

// CreateSaleReturn registra una devolucion parcial o total sin tocar la venta original
// La cantidad devuelta se limita contra lo vendido menos lo ya devuelto
func CreateSaleReturn(
	ctx context.Context,
	user *models.User,
	saleID uuid.UUID,
	reason string,
	inputs []SaleReturnItemInput,
) (models.SaleReturn, error) {
	if len(inputs) == 0 {
		return models.SaleReturn{}, ErrSaleReturnNoItems
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.SaleReturn, error) {
		sale, err := model.Query[models.Sale]().
			With("items", "returns", "returns.items").
			WhereEq("id", saleID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.SaleReturn{}, err
		}
		if sale.Status == models.SaleAnulado {
			return models.SaleReturn{}, ErrSaleReturnVoided
		}
		if sale.ElectronicStatus == models.ElectronicAceptada {
			return models.SaleReturn{}, ErrSaleReturnAccepted
		}

		requested := groupReturnItems(inputs)
		ids := make([]uuid.UUID, 0, len(requested))
		for id := range requested {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool {
			return ids[i].String() < ids[j].String()
		})

		itemsByID := make(map[uuid.UUID]models.SaleItem, len(sale.Items))
		for _, item := range sale.Items {
			itemsByID[item.ID] = item
		}

		previous := returnedLines(sale.Returns)
		lines := make([]saleReturnLine, 0, len(ids))
		quantities := make(map[uuid.UUID]numeric.Decimal)
		var refundSubtotal, refundDiscount, refundTax, refundTotal int64

		for _, saleItemID := range ids {
			item, ok := itemsByID[saleItemID]
			if !ok {
				return models.SaleReturn{}, ErrSaleReturnItemNotFound
			}

			quantity := requested[saleItemID]
			if quantity.Cmp(numeric.Decimal{}) <= 0 {
				return models.SaleReturn{}, ErrSaleReturnQuantity
			}

			before := previous[saleItemID]
			remaining := item.Quantity.Sub(before.Quantity)
			if quantity.Cmp(remaining) > 0 {
				return models.SaleReturn{}, ErrSaleReturnQuantityExceeded
			}

			line := buildSaleReturnLine(item, quantity, before, remaining)
			lines = append(lines, line)

			refundSubtotal += line.BaseTotal
			refundDiscount += line.Discount
			refundTax += line.TaxTotal
			refundTotal += line.Total

			if item.ProductID != nil {
				quantities[*item.ProductID] = quantities[*item.ProductID].Add(quantity)
			}
		}

		fullAnnulment := len(sale.Returns) == 0
		if fullAnnulment {
			for _, item := range sale.Items {
				before := previous[item.ID]
				if before.Quantity.Add(requested[item.ID]).Cmp(item.Quantity) != 0 {
					fullAnnulment = false
					break
				}
			}
		}

		correctionConcept := models.SaleReturnPartialReturn
		if fullAnnulment {
			correctionConcept = models.SaleReturnFullAnnulment
		}

		counter, err := model.Query[models.SaleReturnCounter]().
			WhereEq("id", 1).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.SaleReturn{}, err
		}

		next := counter.LastNumber + 1
		if err := model.Update(ctx, &counter, db.Values{"last_number": next}); err != nil {
			return models.SaleReturn{}, err
		}

		saleReturn := models.SaleReturn{
			ConsecutiveNumber:     sales.ReturnConsecutive(next),
			ReferenceCode:         sales.CreditNoteReference(uuid.NewV7()),
			SaleID:                sale.ID,
			Reason:                reason,
			RefundSubtotal:        refundSubtotal,
			RefundDiscountTotal:   refundDiscount,
			RefundTaxTotal:        refundTax,
			RefundTotal:           refundTotal,
			CorrectionConceptCode: correctionConcept,
			CustomizationID:       20,
			BillNumber:            sale.ElectronicNumber,
			ElectronicStatus:      models.ElectronicNoEnviada,
			ElectronicAttempts:    0,
			ProcessedByUserID:     user.ID,
		}
		if err := model.Create(ctx, &saleReturn); err != nil {
			return models.SaleReturn{}, err
		}

		for _, line := range lines {
			row := models.SaleReturnItem{
				SaleReturnID: saleReturn.ID,
				SaleItemID:   line.SaleItemID,
				Quantity:     line.Quantity,
				UnitPrice:    line.UnitPrice,
				Discount:     line.Discount,
				DiscountRate: line.DiscountRate,
				TaxType:      line.TaxType,
				TaxRate:      line.TaxRate,
				BaseTotal:    line.BaseTotal,
				TaxTotal:     line.TaxTotal,
				Total:        line.Total,
			}
			if err := model.Create(ctx, &row); err != nil {
				return models.SaleReturn{}, err
			}
		}

		if err := restoreStockQuantities(ctx, quantities); err != nil {
			return models.SaleReturn{}, err
		}

		return saleReturn, nil
	})
}

func groupReturnItems(inputs []SaleReturnItemInput) map[uuid.UUID]numeric.Decimal {
	grouped := make(map[uuid.UUID]numeric.Decimal, len(inputs))
	for _, input := range inputs {
		grouped[input.SaleItemID] = grouped[input.SaleItemID].Add(input.Quantity)
	}

	return grouped
}

func returnedLines(returns []models.SaleReturn) map[uuid.UUID]returnedLine {
	lines := make(map[uuid.UUID]returnedLine)
	for _, saleReturn := range returns {
		for _, item := range saleReturn.Items {
			line := lines[item.SaleItemID]
			line.Quantity = line.Quantity.Add(item.Quantity)
			line.Discount += item.Discount
			line.BaseTotal += item.BaseTotal
			line.TaxTotal += item.TaxTotal
			line.Total += item.Total
			lines[item.SaleItemID] = line
		}
	}

	return lines
}

func buildSaleReturnLine(
	item models.SaleItem,
	quantity numeric.Decimal,
	previous returnedLine,
	remaining numeric.Decimal,
) saleReturnLine {
	gross := int64(math.Round(quantity.Float64() * float64(item.UnitPrice)))
	maxDiscount := int64(math.Floor(quantity.Float64() * float64(item.UnitPrice)))

	if quantity.Cmp(remaining) == 0 {
		discount := maxInt64(item.Discount-previous.Discount, 0)
		discount = minInt64(discount, maxDiscount)

		return saleReturnLine{
			SaleItemID:   item.ID,
			Quantity:     quantity,
			UnitPrice:    item.UnitPrice,
			Discount:     discount,
			DiscountRate: sales.DiscountRate(gross, discount),
			TaxType:      item.TaxType,
			TaxRate:      item.TaxRate,
			BaseTotal:    maxInt64(item.BaseTotal-previous.BaseTotal, 0),
			TaxTotal:     maxInt64(item.TaxTotal-previous.TaxTotal, 0),
			Total:        maxInt64(item.Total-previous.Total, 0),
		}
	}

	discount := int64(0)
	if item.Discount > 0 && item.Quantity.Cmp(numeric.Decimal{}) > 0 {
		discount = int64(math.Round(float64(item.Discount) * quantity.Float64() / item.Quantity.Float64()))
	}
	discount = minInt64(discount, item.Discount-previous.Discount)
	discount = minInt64(discount, maxDiscount)

	remainingBase := maxInt64(item.BaseTotal-previous.BaseTotal, 0)
	remainingTax := maxInt64(item.TaxTotal-previous.TaxTotal, 0)

	total := gross - discount
	total = minInt64(total, item.Total-previous.Total)
	total = maxInt64(total, 0)

	tax := int64(0)
	if item.Total > 0 && item.TaxTotal > 0 {
		tax = int64(math.Round(float64(total) * float64(item.TaxTotal) / float64(item.Total)))
	}
	tax = minInt64(tax, remainingTax)
	tax = minInt64(tax, total)

	base := total - tax
	if base > remainingBase {
		base = remainingBase
		tax = total - base
	}

	return saleReturnLine{
		SaleItemID:   item.ID,
		Quantity:     quantity,
		UnitPrice:    item.UnitPrice,
		Discount:     maxInt64(discount, 0),
		DiscountRate: sales.DiscountRate(gross, maxInt64(discount, 0)),
		TaxType:      item.TaxType,
		TaxRate:      item.TaxRate,
		BaseTotal:    maxInt64(base, 0),
		TaxTotal:     maxInt64(tax, 0),
		Total:        maxInt64(total, 0),
	}
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
