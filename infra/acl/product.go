// Package acl contains stub implementations of the ACL interfaces defined in the
// domain layer. Replace these with real RPC/HTTP clients in production.
package acl

import (
	domainacl "github.com/leo-hope/ddd-go-examples/domain/acl"
	"github.com/leo-hope/ddd-go/common"
)

// ProductServiceImpl calls the external product bounded context.
type ProductServiceImpl struct{}

func NewProductService() *ProductServiceImpl { return &ProductServiceImpl{} }

func (s *ProductServiceImpl) GetProduct(productID string) (common.Result[*domainacl.ProductDTO], error) {
	// TODO: call external product service via gRPC/HTTP.
	return common.Success[*domainacl.ProductDTO](nil), nil
}
