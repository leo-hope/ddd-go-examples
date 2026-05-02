// Package acl contains the Anti-Corruption Layer interfaces that the domain
// uses to communicate with other bounded contexts. Implementations live in
// the infrastructure layer.
package acl

import "github.com/leo-hope/ddd-go/common"

// ProductDTO carries product data from the product bounded context.
type ProductDTO struct {
	ProductID   string
	Name        string
	Description string
}

// ProductService is the ACL gateway to the product bounded context.
type ProductService interface {
	GetProduct(productID string) (common.Result[*ProductDTO], error)
}
