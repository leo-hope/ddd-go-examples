package product

import (
	"crypto/rand"
	"fmt"
)

// DomainService handles product operations that don't belong on the aggregate root.
type DomainService struct{}

func NewDomainService() *DomainService { return &DomainService{} }

// NextID generates a new UUID for a product.
func (s *DomainService) NextID() string { return newUUID() }

// CreateProduct builds a validated Product from raw fields.
func (s *DomainService) CreateProduct(productID, name, description string) (*Product, error) {
	return New(productID, name, description), nil
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
