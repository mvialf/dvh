package valueobjects

import (
	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/pkg/money"
)

type MaterialSeleccionado struct {
	ID          uuid.UUID
	Descripcion string
	Precio      money.Money
}

type Materiales struct {
	Vidrio1         MaterialSeleccionado
	Vidrio2         MaterialSeleccionado
	Separador       MaterialSeleccionado
	Pulido          MaterialSeleccionado
	SelloPrimario   MaterialSeleccionado
	SelloSecundario MaterialSeleccionado
}
