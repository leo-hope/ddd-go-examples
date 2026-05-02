package product

// Status is the lifecycle state of a product.
type Status int

const (
	StatusInactive Status = 0
	StatusActive   Status = 1
)

// Product is the aggregate root for the product bounded context.
// All business mutations are expressed as methods on this type.
type Product struct {
	productID          string
	name               string
	description        string
	status             Status
	deleted            bool
	creator            string
	operator           string
	concurrencyVersion int
}

// New creates a brand-new active Product.
func New(productID, name, description string) *Product {
	return &Product{
		productID:   productID,
		name:        name,
		description: description,
		status:      StatusActive,
	}
}

// Load reconstructs a Product from persisted data.
func Load(productID, name, description string, status Status, deleted bool, creator, operator string, version int) *Product {
	return &Product{
		productID:          productID,
		name:               name,
		description:        description,
		status:             status,
		deleted:            deleted,
		creator:            creator,
		operator:           operator,
		concurrencyVersion: version,
	}
}

func (p *Product) ProductID() string       { return p.productID }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Status() Status          { return p.status }
func (p *Product) IsDeleted() bool         { return p.deleted }
func (p *Product) Creator() string         { return p.creator }
func (p *Product) Operator() string        { return p.operator }
func (p *Product) ConcurrencyVersion() int { return p.concurrencyVersion }

// Update applies a name and description change.
func (p *Product) Update(name, description string) {
	p.name = name
	p.description = description
}

// Activate enables the product for sale.
func (p *Product) Activate(operator string) {
	p.status = StatusActive
	p.operator = operator
}

// Deactivate suspends the product.
func (p *Product) Deactivate(operator string) {
	p.status = StatusInactive
	p.operator = operator
}

// Remove soft-deletes the product.
func (p *Product) Remove(operator string) {
	p.deleted = true
	p.operator = operator
}
