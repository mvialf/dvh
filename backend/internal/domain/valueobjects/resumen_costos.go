package valueobjects

import (
	"github.com/shopspring/decimal"
	"github.com/mvial/dvhpro-backend/pkg/money"
)

type CostoItem struct {
	Concepto string
	Cantidad decimal.Decimal
	Unidad   string
	Precio   money.Money
	Total    money.Money
}

type ResumenCostos struct {
	Items []CostoItem
	Total money.Money
}

// NewResumenCostos crea un nuevo resumen de costos
func NewResumenCostos(items []CostoItem) ResumenCostos {
	total := money.Zero()
	for _, item := range items {
		total = total.Add(item.Total)
	}

	return ResumenCostos{
		Items: items,
		Total: total,
	}
}
