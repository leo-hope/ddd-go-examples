package product

import (
	"context"

	"github.com/leo-hope/ddd-go/common"
	"github.com/leo-hope/ddd-go/core"
)

// ProductAppService is the application service for the product bounded context.
// It dispatches all commands through the CommandBus so that validators and
// interceptors participate in every operation.
//
// Business errors (BizError) are absorbed into the result envelope so callers
// always receive (Result, nil) — mirroring the Java exception-to-result
// conversion done by DefaultCommandExceptionHandler.
type ProductAppService struct {
	bus core.CommandBus
}

func NewProductAppService(bus core.CommandBus) *ProductAppService {
	return &ProductAppService{bus: bus}
}

func (s *ProductAppService) CreateProduct(ctx context.Context, cmd *CreateProductCommand) (common.Result[string], error) {
	result, err := core.Dispatch[common.Result[string]](ctx, s.bus, cmd)
	if err != nil {
		return absorbErr[string](err)
	}
	return result, nil
}

func (s *ProductAppService) UpdateProduct(ctx context.Context, cmd *UpdateProductCommand) (common.Result[string], error) {
	result, err := core.Dispatch[common.Result[string]](ctx, s.bus, cmd)
	if err != nil {
		return absorbErr[string](err)
	}
	return result, nil
}

func (s *ProductAppService) GetProduct(ctx context.Context, cmd *GetProductCommand) (common.Result[ProductDTO], error) {
	result, err := core.Dispatch[common.Result[ProductDTO]](ctx, s.bus, cmd)
	if err != nil {
		return absorbErr[ProductDTO](err)
	}
	return result, nil
}

func (s *ProductAppService) QueryProducts(ctx context.Context, cmd *QueryProductCommand) (common.PagingResult[ProductDTO], error) {
	result, err := core.Dispatch[common.PagingResult[ProductDTO]](ctx, s.bus, cmd)
	if err != nil {
		return absorbPagingErr[ProductDTO](err)
	}
	return result, nil
}

func (s *ProductAppService) ActivateProduct(ctx context.Context, cmd *ActivateProductCommand) (common.Result[string], error) {
	result, err := core.Dispatch[common.Result[string]](ctx, s.bus, cmd)
	if err != nil {
		return absorbErr[string](err)
	}
	return result, nil
}

func (s *ProductAppService) DeactivateProduct(ctx context.Context, cmd *DeactivateProductCommand) (common.Result[string], error) {
	result, err := core.Dispatch[common.Result[string]](ctx, s.bus, cmd)
	if err != nil {
		return absorbErr[string](err)
	}
	return result, nil
}

func (s *ProductAppService) RemoveProduct(ctx context.Context, cmd *RemoveProductCommand) (common.Result[string], error) {
	result, err := core.Dispatch[common.Result[string]](ctx, s.bus, cmd)
	if err != nil {
		return absorbErr[string](err)
	}
	return result, nil
}

// absorbErr converts an error into a failure Result[T] with nil error.
// BizErrors map to their own code; all others map to SYS_ERROR.
func absorbErr[T any](err error) (common.Result[T], error) {
	if bizErr, ok := common.IsBizError(err); ok {
		return common.Failure[T](bizErr.ErrorCode.Code(), bizErr.Detail), nil
	}
	return common.FailureFrom[T](common.ErrSystem), nil
}

// absorbPagingErr is the PagingResult variant of absorbErr.
func absorbPagingErr[T any](err error) (common.PagingResult[T], error) {
	if bizErr, ok := common.IsBizError(err); ok {
		return common.PagingResult[T]{
			MultiResult: common.MultiResult[T]{
				BaseResult: common.FailureBaseResult(bizErr.ErrorCode.Code(), bizErr.Detail),
			},
		}, nil
	}
	return common.PagingFailure[T](common.ErrSystem), nil
}
