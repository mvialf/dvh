package calculator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalcularArea(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name     string
		ancho    int
		alto     int
		expected string
	}{
		{"1200x800", 1200, 800, "0.9600"},
		{"1000x1000", 1000, 1000, "1.0000"},
		{"500x300", 500, 300, "0.1500"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			area := calc.CalcularArea(tt.ancho, tt.alto)
			assert.Equal(t, tt.expected, area.StringFixed(4))
		})
	}
}

func TestCalcularPerimetro(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name     string
		ancho    int
		alto     int
		expected string
	}{
		{"1200x800", 1200, 800, "4.0000"},
		{"1000x1000", 1000, 1000, "4.0000"},
		{"500x300", 500, 300, "1.6000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			perimetro := calc.CalcularPerimetro(tt.ancho, tt.alto)
			assert.Equal(t, tt.expected, perimetro.StringFixed(4))
		})
	}
}

func TestValidarDimensiones(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name        string
		ancho       int
		alto        int
		shouldError bool
	}{
		{"válido", 1200, 800, false},
		{"ancho muy pequeño", 50, 800, true},
		{"ancho muy grande", 3500, 800, true},
		{"alto muy pequeño", 1200, 50, true},
		{"alto muy grande", 1200, 2500, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := calc.ValidarDimensiones(tt.ancho, tt.alto)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
