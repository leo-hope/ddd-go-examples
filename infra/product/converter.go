package product

import domainproduct "github.com/leo-hope/ddd-go-examples/domain/product"

// Converter performs bidirectional conversion between the Product domain entity
// and the ProductDO persistence data object.
type Converter struct{}

func NewConverter() *Converter { return &Converter{} }

func (c *Converter) Serialize(p *domainproduct.Product) *ProductDO {
	return &ProductDO{
		ID:          p.ProductID(),
		Name:        p.Name(),
		Description: p.Description(),
		Status:      int(p.Status()),
		Deleted:     p.IsDeleted(),
		Creator:     p.Creator(),
		Operator:    p.Operator(),
	}
}

func (c *Converter) Deserialize(do *ProductDO) *domainproduct.Product {
	return domainproduct.Load(
		do.ID,
		do.Name,
		do.Description,
		domainproduct.Status(do.Status),
		do.Deleted,
		do.Creator,
		do.Operator,
		0,
	)
}
