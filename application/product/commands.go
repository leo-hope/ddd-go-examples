// Package product implements the application layer for the product bounded context.
package product

import "github.com/leo-hope/ddd-go/common"

// CreateProductCommand creates a new product.
type CreateProductCommand struct {
	common.BaseCommand[common.Result[string]]
	Name        string
	Description string
}

// UpdateProductCommand changes an existing product's name and description.
type UpdateProductCommand struct {
	common.BaseCommand[common.Result[string]]
	ProductID   string
	Name        string
	Description string
}

// GetProductCommand retrieves one product by ID.
type GetProductCommand struct {
	common.BaseCommand[common.Result[ProductDTO]]
	ProductID string
}

// QueryProductCommand searches products with optional criteria and pagination.
type QueryProductCommand struct {
	common.PagingQuery[common.PagingResult[ProductDTO]]
	ProductID string
	Name      string
}

// ActivateProductCommand enables a product for sale.
type ActivateProductCommand struct {
	common.BaseCommand[common.Result[string]]
	ProductID string
	Operator  string
}

// DeactivateProductCommand suspends a product.
type DeactivateProductCommand struct {
	common.BaseCommand[common.Result[string]]
	ProductID string
	Operator  string
}

// RemoveProductCommand soft-deletes a product.
type RemoveProductCommand struct {
	common.BaseCommand[common.Result[string]]
	ProductID string
	Operator  string
}
