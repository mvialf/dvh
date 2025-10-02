package services

import (
	"fmt"

	"github.com/mvial/dvhpro-backend/internal/domain/entities"
	"github.com/mvial/dvhpro-backend/internal/domain/valueobjects"
	"github.com/mvial/dvhpro-backend/pkg/calculator"
)

type CalculadoraCostos struct {
	calculator *calculator.DVHCalculator
}

func NewCalculadoraCostos() *CalculadoraCostos {
	return &CalculadoraCostos{
		calculator: calculator.NewDVHCalculator(),
	}
}

// CalcularCotizacion calcula todos los costos de una cotización
func (c *CalculadoraCostos) CalcularCotizacion(
	anchoMM, altoMM int,
	vidrio1 *entities.PrecioVidrio,
	vidrio2 *entities.PrecioVidrio,
	separador *entities.PrecioSeparador,
	pulido *entities.PrecioPulido,
	selloPrimario *entities.PrecioSello,
	selloSecundario *entities.PrecioSello,
) (valueobjects.Dimensiones, valueobjects.Materiales, valueobjects.ResumenCostos, error) {
	// Validar dimensiones
	if err := c.calculator.ValidarDimensiones(anchoMM, altoMM); err != nil {
		return valueobjects.Dimensiones{}, valueobjects.Materiales{}, valueobjects.ResumenCostos{}, err
	}

	// Calcular área y perímetro
	area := c.calculator.CalcularArea(anchoMM, altoMM)
	perimetro := c.calculator.CalcularPerimetro(anchoMM, altoMM)

	// Crear dimensiones
	dimensiones := valueobjects.NewDimensiones(anchoMM, altoMM, area, perimetro)

	// Calcular costos de cada material
	costoVidrio1 := vidrio1.PrecioM2.Mul(area)
	costoVidrio2 := vidrio2.PrecioM2.Mul(area)
	costoSeparador := separador.PrecioML.Mul(perimetro)
	costoPulido := pulido.PrecioML.Mul(perimetro)
	costoSelloPrimario := selloPrimario.PrecioML.Mul(perimetro)
	costoSelloSecundario := selloSecundario.PrecioML.Mul(perimetro)

	// Crear materiales seleccionados
	materiales := valueobjects.Materiales{
		Vidrio1: valueobjects.MaterialSeleccionado{
			ID:          vidrio1.ID,
			Descripcion: fmt.Sprintf("%s %smm", vidrio1.TipoVidrio, vidrio1.GrosorMM.String()),
			Precio:      vidrio1.PrecioM2,
		},
		Vidrio2: valueobjects.MaterialSeleccionado{
			ID:          vidrio2.ID,
			Descripcion: fmt.Sprintf("%s %smm", vidrio2.TipoVidrio, vidrio2.GrosorMM.String()),
			Precio:      vidrio2.PrecioM2,
		},
		Separador: valueobjects.MaterialSeleccionado{
			ID:          separador.ID,
			Descripcion: fmt.Sprintf("Separador %smm %s", separador.EspesorMM.String(), separador.Color),
			Precio:      separador.PrecioML,
		},
		Pulido: valueobjects.MaterialSeleccionado{
			ID:          pulido.ID,
			Descripcion: pulido.TipoPulido,
			Precio:      pulido.PrecioML,
		},
		SelloPrimario: valueobjects.MaterialSeleccionado{
			ID:          selloPrimario.ID,
			Descripcion: fmt.Sprintf("Sello Primario - %s", selloPrimario.Subtipo),
			Precio:      selloPrimario.PrecioML,
		},
		SelloSecundario: valueobjects.MaterialSeleccionado{
			ID:          selloSecundario.ID,
			Descripcion: fmt.Sprintf("Sello Secundario - %s", selloSecundario.Subtipo),
			Precio:      selloSecundario.PrecioML,
		},
	}

	// Crear items de costos
	items := []valueobjects.CostoItem{
		{
			Concepto: fmt.Sprintf("Vidrio 1 - %s", materiales.Vidrio1.Descripcion),
			Cantidad: area,
			Unidad:   "m²",
			Precio:   vidrio1.PrecioM2,
			Total:    costoVidrio1,
		},
		{
			Concepto: fmt.Sprintf("Vidrio 2 - %s", materiales.Vidrio2.Descripcion),
			Cantidad: area,
			Unidad:   "m²",
			Precio:   vidrio2.PrecioM2,
			Total:    costoVidrio2,
		},
		{
			Concepto: materiales.Separador.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   separador.PrecioML,
			Total:    costoSeparador,
		},
		{
			Concepto: materiales.Pulido.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   pulido.PrecioML,
			Total:    costoPulido,
		},
		{
			Concepto: materiales.SelloPrimario.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   selloPrimario.PrecioML,
			Total:    costoSelloPrimario,
		},
		{
			Concepto: materiales.SelloSecundario.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   selloSecundario.PrecioML,
			Total:    costoSelloSecundario,
		},
	}

	// Crear resumen de costos
	resumen := valueobjects.NewResumenCostos(items)

	return dimensiones, materiales, resumen, nil
}
