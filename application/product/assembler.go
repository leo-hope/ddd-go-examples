package product

import domainproduct "github.com/leo-hope/ddd-go-examples/domain/product"

// Assembler converts Product domain entities to ProductDTO.
type Assembler struct{}

func NewAssembler() *Assembler { return &Assembler{} }

func (a *Assembler) Assemble(p *domainproduct.Product) ProductDTO {
	return ProductDTO{
		ProductID:   p.ProductID(),
		Name:        p.Name(),
		Description: p.Description(),
		Status:      int(p.Status()),
		Deleted:     p.IsDeleted(),
		Creator:     p.Creator(),
		Operator:    p.Operator(),
	}
}
