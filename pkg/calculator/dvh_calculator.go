package calculator

import (
	"github.com/shopspring/decimal"
)

type DVHCalculator struct{}

func NewDVHCalculator() *DVHCalculator {
	return &DVHCalculator{}
}

// CalcularArea calcula el área en m² dado ancho y alto en mm
func (c *DVHCalculator) CalcularArea(anchoMM, altoMM int) decimal.Decimal {
	// Convertir mm a m y calcular área
	anchoM := decimal.NewFromInt(int64(anchoMM)).Div(decimal.NewFromInt(1000))
	altoM := decimal.NewFromInt(int64(altoMM)).Div(decimal.NewFromInt(1000))

	area := anchoM.Mul(altoM)
	return area.Round(4) // 4 decimales de precisión
}

// CalcularPerimetro calcula el perímetro en ml dado ancho y alto en mm
func (c *DVHCalculator) CalcularPerimetro(anchoMM, altoMM int) decimal.Decimal {
	// Perímetro = 2 * (ancho + alto) en metros lineales
	anchoM := decimal.NewFromInt(int64(anchoMM)).Div(decimal.NewFromInt(1000))
	altoM := decimal.NewFromInt(int64(altoMM)).Div(decimal.NewFromInt(1000))

	perimetro := anchoM.Add(altoM).Mul(decimal.NewFromInt(2))
	return perimetro.Round(4)
}

// ValidarDimensiones valida que las dimensiones estén en rango permitido
func (c *DVHCalculator) ValidarDimensiones(anchoMM, altoMM int) error {
	if anchoMM < 100 || anchoMM > 3000 {
		return ErrAnchoFueraDeRango
	}
	if altoMM < 100 || altoMM > 2000 {
		return ErrAltoFueraDeRango
	}
	return nil
}

// Errores
var (
	ErrAnchoFueraDeRango = &ValidationError{"ancho_mm", "debe estar entre 100 y 3000 mm"}
	ErrAltoFueraDeRango  = &ValidationError{"altura_mm", "debe estar entre 100 y 2000 mm"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
