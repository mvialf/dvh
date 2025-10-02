package valueobjects

import (
	"github.com/shopspring/decimal"
)

type Dimensiones struct {
	AnchoMM     int
	AltoMM      int
	AreaM2      decimal.Decimal
	PerimetroML decimal.Decimal
}

// NewDimensiones crea un nuevo value object de dimensiones
func NewDimensiones(anchoMM, altoMM int, areaM2, perimetroML decimal.Decimal) Dimensiones {
	return Dimensiones{
		AnchoMM:     anchoMM,
		AltoMM:      altoMM,
		AreaM2:      areaM2,
		PerimetroML: perimetroML,
	}
}
