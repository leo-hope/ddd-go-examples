package order

import (
	"context"
	"reflect"

	"github.com/leo-hope/ddd-go-examples/domain/acl"
	domainorder "github.com/leo-hope/ddd-go-examples/domain/order"
	"github.com/leo-hope/ddd-go/common"
	"github.com/leo-hope/ddd-go/core"
)

// ── CreateOrder ───────────────────────────────────────────────────────────────

type CreateOrderHandler struct {
	repo         domainorder.Repository
	svc          *domainorder.DomainService
	stockSvc     acl.StockService
	marketingSvc acl.MarketingService
	eventBus     core.EventBus
}

func NewCreateOrderHandler(
	repo domainorder.Repository,
	svc *domainorder.DomainService,
	stockSvc acl.StockService,
	marketingSvc acl.MarketingService,
	bus core.EventBus,
) *CreateOrderHandler {
	return &CreateOrderHandler{
		repo: repo, svc: svc,
		stockSvc: stockSvc, marketingSvc: marketingSvc,
		eventBus: bus,
	}
}

func (h *CreateOrderHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*CreateOrderCommand)(nil))
}

func (h *CreateOrderHandler) Handle(ctx context.Context, cmd any) (any, error) {
	c := cmd.(*CreateOrderCommand)

	// Generate order ID.
	orderID := domainorder.OrderIDFrom(h.svc.NextID())

	// Lock stock (ACL call to the inventory bounded context).
	if err := h.stockSvc.LockStock(orderID.Value(), c.SkuID, c.SkuQuantity); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}

	// Calculate price (ACL call to the marketing bounded context).
	calcReq := acl.CalcPriceRequest{
		BuyerID:  c.BuyerID,
		SellerID: c.SellerID,
		Items: []acl.OrderItemInfo{
			{SkuID: c.SkuID, Quantity: c.SkuQuantity, Price: c.SkuPrice},
		},
	}
	calcResp, err := h.marketingSvc.CalcPrice(calcReq)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}

	// Build the Order aggregate.
	order := domainorder.NewOrder(orderID)
	order.SetBuyerID(c.BuyerID)
	order.SetSellerID(c.SellerID)
	order.SetTitle("order-" + c.SkuID)

	// Determine unit price: use marketing response when available, fall back to command price.
	unitPrice := c.SkuPrice
	if calcResp != nil && calcResp.FinalAmount > 0 {
		unitPrice = calcResp.FinalAmount / float64(c.SkuQuantity)
	}
	item := domainorder.NewOrderItem(
		domainorder.ProductIDFrom(c.SkuID),
		c.SkuID,
		domainorder.NewMoney(unitPrice),
		c.SkuQuantity,
	)
	order.AddItem(item)

	if err := order.Validate(); err != nil {
		return common.NewBizError(common.ErrParams, err.Error()), nil
	}

	// Persist.
	if err := h.repo.CreateOrder(order); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}

	h.eventBus.Publish(ctx, domainorder.NewCreatedEvent(orderID.Value()))
	return common.Success(orderID.Value()), nil
}

// ── OrderPay ──────────────────────────────────────────────────────────────────

type OrderPayHandler struct {
	repo domainorder.Repository
}

func NewOrderPayHandler(repo domainorder.Repository) *OrderPayHandler {
	return &OrderPayHandler{repo: repo}
}

func (h *OrderPayHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*OrderPayCommand)(nil))
}

func (h *OrderPayHandler) Handle(_ context.Context, cmd any) (any, error) {
	c := cmd.(*OrderPayCommand)

	order, err := h.repo.GetOrder(c.OrderID)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}

	// For the demo the repository returns a CREATED order, so we confirm then pay.
	if err := order.Confirm(); err != nil {
		return common.Failure[string](common.CodeSysError, err.Error()), nil
	}
	if err := order.Pay(); err != nil {
		return common.Failure[string](common.CodeSysError, err.Error()), nil
	}

	if err := h.repo.OrderPay(order); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	return common.Success(c.OrderID), nil
}
