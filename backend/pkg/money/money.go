package money

import (
	"database/sql/driver"
	"fmt"

	"github.com/shopspring/decimal"
)

// Money representa un valor monetario con precisión decimal
type Money struct {
	amount decimal.Decimal
}

// NewMoney crea un nuevo Money desde un float64
func NewMoney(amount float64) Money {
	return Money{amount: decimal.NewFromFloat(amount)}
}

// NewMoneyFromString crea un nuevo Money desde un string
func NewMoneyFromString(amount string) (Money, error) {
	d, err := decimal.NewFromString(amount)
	if err != nil {
		return Money{}, fmt.Errorf("invalid money string: %w", err)
	}
	return Money{amount: d}, nil
}

// NewMoneyFromDecimal crea un nuevo Money desde un decimal.Decimal
func NewMoneyFromDecimal(amount decimal.Decimal) Money {
	return Money{amount: amount}
}

// Zero retorna un Money con valor 0
func Zero() Money {
	return Money{amount: decimal.Zero}
}

// Amount retorna el valor como decimal.Decimal
func (m Money) Amount() decimal.Decimal {
	return m.amount
}

// Float64 retorna el valor como float64
func (m Money) Float64() float64 {
	f, _ := m.amount.Float64()
	return f
}

// String retorna el valor como string con 2 decimales
func (m Money) String() string {
	return m.amount.StringFixed(2)
}

// Add suma dos Money
func (m Money) Add(other Money) Money {
	return Money{amount: m.amount.Add(other.amount)}
}

// Sub resta dos Money
func (m Money) Sub(other Money) Money {
	return Money{amount: m.amount.Sub(other.amount)}
}

// Mul multiplica Money por un decimal
func (m Money) Mul(multiplier decimal.Decimal) Money {
	return Money{amount: m.amount.Mul(multiplier)}
}

// Div divide Money por un decimal
func (m Money) Div(divisor decimal.Decimal) Money {
	return Money{amount: m.amount.Div(divisor)}
}

// IsZero retorna true si el valor es 0
func (m Money) IsZero() bool {
	return m.amount.IsZero()
}

// IsPositive retorna true si el valor es > 0
func (m Money) IsPositive() bool {
	return m.amount.IsPositive()
}

// IsNegative retorna true si el valor es < 0
func (m Money) IsNegative() bool {
	return m.amount.IsNegative()
}

// GreaterThan retorna true si m > other
func (m Money) GreaterThan(other Money) bool {
	return m.amount.GreaterThan(other.amount)
}

// LessThan retorna true si m < other
func (m Money) LessThan(other Money) bool {
	return m.amount.LessThan(other.amount)
}

// Equal retorna true si m == other
func (m Money) Equal(other Money) bool {
	return m.amount.Equal(other.amount)
}

// Scan implementa sql.Scanner para leer desde DB
func (m *Money) Scan(value interface{}) error {
	if value == nil {
		m.amount = decimal.Zero
		return nil
	}

	switch v := value.(type) {
	case float64:
		m.amount = decimal.NewFromFloat(v)
	case int64:
		m.amount = decimal.NewFromInt(v)
	case string:
		d, err := decimal.NewFromString(v)
		if err != nil {
			return fmt.Errorf("failed to scan money: %w", err)
		}
		m.amount = d
	case []byte:
		d, err := decimal.NewFromString(string(v))
		if err != nil {
			return fmt.Errorf("failed to scan money: %w", err)
		}
		m.amount = d
	default:
		return fmt.Errorf("unsupported type for Money: %T", value)
	}

	return nil
}

// Value implementa driver.Valuer para escribir a DB
func (m Money) Value() (driver.Value, error) {
	f, _ := m.amount.Float64()
	return f, nil
}
