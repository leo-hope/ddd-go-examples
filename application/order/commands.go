// Package order implements the application layer for the order bounded context.
package order

import "github.com/leo-hope/ddd-go/common"

// CreateOrderCommand initiates the creation of a new order.
type CreateOrderCommand struct {
	common.BaseCommand[common.Result[string]]
	BuyerID     string
	SellerID    string
	SkuID       string
	SkuQuantity int
	SkuPrice    float64 // unit price supplied by caller for demo; in production comes from catalogue
}

// OrderPayCommand triggers the payment state transition for an existing order.
type OrderPayCommand struct {
	common.BaseCommand[common.Result[string]]
	OrderID string
}
