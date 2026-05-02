package product

// ProductDTO is the external representation of a product returned to callers.
type ProductDTO struct {
	ProductID   string
	Name        string
	Description string
	Status      int
	Deleted     bool
	Creator     string
	Operator    string
}
