// Package product contains the infrastructure implementations for the product
// bounded context: repository, converter, and data objects.
package product

// ProductDO is the persistence data object for a product row.
type ProductDO struct {
	ID          string
	Name        string
	Description string
	Status      int
	Deleted     bool
	Creator     string
	Operator    string
}
