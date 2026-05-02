package order

import "fmt"

// Money is an immutable value object representing a monetary amount.
// Stored as integer cents to avoid floating-point precision issues.
type Money struct {
	cents int64
}

// Zero is the additive identity for Money.
var Zero = Money{cents: 0}

// NewMoney creates a Money from a float64 (e.g. 9.99 → 999 cents).
func NewMoney(amount float64) Money {
	return Money{cents: int64(amount * 100)}
}

func (m Money) Add(other Money) Money          { return Money{cents: m.cents + other.cents} }
func (m Money) Subtract(other Money) Money     { return Money{cents: m.cents - other.cents} }
func (m Money) Multiply(qty int) Money         { return Money{cents: m.cents * int64(qty)} }
func (m Money) IsGreaterThan(other Money) bool { return m.cents > other.cents }
func (m Money) IsZero() bool                   { return m.cents == 0 }
func (m Money) Float64() float64               { return float64(m.cents) / 100 }
func (m Money) String() string                 { return fmt.Sprintf("%.2f", m.Float64()) }
