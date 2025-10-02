package entities

import (
	"time"

	"github.com/google/uuid"
)

type Cliente struct {
	ID        uuid.UUID
	Nombre    string
	Email     string
	Telefono  string
	Empresa   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewCliente crea un nuevo cliente
func NewCliente(nombre, email, telefono, empresa string) *Cliente {
	return &Cliente{
		ID:        uuid.New(),
		Nombre:    nombre,
		Email:     email,
		Telefono:  telefono,
		Empresa:   empresa,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Validate valida los datos del cliente
func (c *Cliente) Validate() error {
	if c.Nombre == "" {
		return ErrNombreRequerido
	}
	if c.Email != "" && !isValidEmail(c.Email) {
		return ErrEmailInvalido
	}
	return nil
}

func isValidEmail(email string) bool {
	// Validación simple de email
	// En producción usar regex o librería de validación
	return len(email) > 3 && contains(email, "@") && contains(email, ".")
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

var (
	ErrNombreRequerido = &ValidationError{"nombre", "es requerido"}
	ErrEmailInvalido   = &ValidationError{"email", "formato inválido"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
