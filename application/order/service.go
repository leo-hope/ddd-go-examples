package order

import (
	"context"

	"github.com/leo-hope/ddd-go/common"
)

// OrderAppService orchestrates order use cases.
// It injects handlers directly (rather than going through a CommandBus) to
// demonstrate the alternative injection style shown in the Java demo.
type OrderAppService struct {
	createHandler *CreateOrderHandler
	payHandler    *OrderPayHandler
}

func NewOrderAppService(create *CreateOrderHandler, pay *OrderPayHandler) *OrderAppService {
	return &OrderAppService{createHandler: create, payHandler: pay}
}

func (s *OrderAppService) CreateOrder(ctx context.Context, cmd *CreateOrderCommand) (common.Result[string], error) {
	raw, err := s.createHandler.Handle(ctx, cmd)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	return raw.(common.Result[string]), nil
}

func (s *OrderAppService) OrderPay(ctx context.Context, cmd *OrderPayCommand) (common.Result[string], error) {
	raw, err := s.payHandler.Handle(ctx, cmd)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	return raw.(common.Result[string]), nil
}
