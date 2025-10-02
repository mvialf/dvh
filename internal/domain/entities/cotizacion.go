package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/domain/valueobjects"
)

type EstadoCotizacion string

const (
	EstadoBorrador  EstadoCotizacion = "borrador"
	EstadoEnviada   EstadoCotizacion = "enviada"
	EstadoAprobada  EstadoCotizacion = "aprobada"
	EstadoRechazada EstadoCotizacion = "rechazada"
)

type Cotizacion struct {
	ID               uuid.UUID
	NumeroCotizacion string
	ClienteID        uuid.UUID
	Dimensiones      valueobjects.Dimensiones
	Materiales       valueobjects.Materiales
	ResumenCostos    valueobjects.ResumenCostos
	Estado           EstadoCotizacion
	Notas            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewCotizacion crea una nueva cotización
func NewCotizacion(
	clienteID uuid.UUID,
	dimensiones valueobjects.Dimensiones,
	materiales valueobjects.Materiales,
	resumenCostos valueobjects.ResumenCostos,
	notas string,
) *Cotizacion {
	return &Cotizacion{
		ID:            uuid.New(),
		ClienteID:     clienteID,
		Dimensiones:   dimensiones,
		Materiales:    materiales,
		ResumenCostos: resumenCostos,
		Estado:        EstadoBorrador,
		Notas:         notas,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

// EsBorrador retorna true si la cotización está en estado borrador
func (c *Cotizacion) EsBorrador() bool {
	return c.Estado == EstadoBorrador
}

// PuedeSerModificada retorna true si la cotización puede ser modificada
func (c *Cotizacion) PuedeSerModificada() bool {
	return c.EsBorrador()
}

// Enviar cambia el estado a enviada
func (c *Cotizacion) Enviar() error {
	if !c.EsBorrador() {
		return ErrCotizacionNoEsBorrador
	}
	c.Estado = EstadoEnviada
	c.UpdatedAt = time.Now()
	return nil
}

// Aprobar cambia el estado a aprobada
func (c *Cotizacion) Aprobar() error {
	if c.Estado != EstadoEnviada {
		return ErrCotizacionNoEnviada
	}
	c.Estado = EstadoAprobada
	c.UpdatedAt = time.Now()
	return nil
}

// Rechazar cambia el estado a rechazada
func (c *Cotizacion) Rechazar() error {
	if c.Estado != EstadoEnviada {
		return ErrCotizacionNoEnviada
	}
	c.Estado = EstadoRechazada
	c.UpdatedAt = time.Now()
	return nil
}

var (
	ErrCotizacionNoEsBorrador = &DomainError{"cotización no está en estado borrador"}
	ErrCotizacionNoEnviada    = &DomainError{"cotización no está en estado enviada"}
)

type DomainError struct {
	Message string
}

func (e *DomainError) Error() string {
	return e.Message
}
