// Package order contains the infrastructure implementations for the order
// bounded context.
package order

// OrderDO is the persistence data object for an order row.
type OrderDO struct {
	ID       string
	Title    string
	SkuID    string
	Quantity int
}
