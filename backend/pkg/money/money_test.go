package money

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestNewMoney(t *testing.T) {
	m := NewMoney(100.50)
	assert.Equal(t, "100.50", m.String())
}

func TestMoneyAdd(t *testing.T) {
	m1 := NewMoney(100.50)
	m2 := NewMoney(50.25)

	result := m1.Add(m2)

	assert.Equal(t, "150.75", result.String())
}

func TestMoneyMul(t *testing.T) {
	m := NewMoney(45.50)
	area := decimal.NewFromFloat(0.96)

	result := m.Mul(area)

	assert.Equal(t, "43.68", result.String())
}

func TestMoneyComparison(t *testing.T) {
	m1 := NewMoney(100.00)
	m2 := NewMoney(50.00)

	assert.True(t, m1.GreaterThan(m2))
	assert.True(t, m2.LessThan(m1))
	assert.False(t, m1.Equal(m2))
}

func TestMoneyFromString(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		shouldError bool
	}{
		{"Valid", "123.45", "123.45", false},
		{"Integer", "100", "100.00", false},
		{"Invalid", "abc", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewMoneyFromString(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, m.String())
			}
		})
	}
}
