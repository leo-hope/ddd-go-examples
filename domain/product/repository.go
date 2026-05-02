package product

import "github.com/leo-hope/ddd-go/common"

// Repository defines the persistence contract for the Product aggregate.
// Implementations live in the infrastructure layer.
type Repository interface {
	Save(p *Product) error
	FindByID(id string) (*Product, error)
	Update(p *Product) error
	NextID() string
	Deactivate(p *Product) error
	Activate(p *Product) error
	Remove(p *Product) error
	Query(q Query) (common.PagingResult[*Product], error)
}

// Query holds the search criteria for product queries.
type Query struct {
	ProductID string
	Name      string
	PageNum   int
	PageSize  int
}
