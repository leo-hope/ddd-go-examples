package order

import (
	"log/slog"

	domainorder "github.com/leo-hope/ddd-go-examples/domain/order"
)

// Repository is the infrastructure implementation of domain/order.Repository.
type Repository struct{}

func NewRepository() *Repository { return &Repository{} }

func (r *Repository) GetOrder(orderID string) (*domainorder.Order, error) {
	// TODO: load from DB and deserialise.
	// Stub: return a synthetic CREATED order.
	slog.Info("getOrder", "orderId", orderID)
	order := domainorder.NewOrder(domainorder.OrderIDFrom(orderID))
	order.SetTitle("stub-order")
	order.SetBuyerID("buyer-1")
	order.SetSellerID("seller-1")
	item := domainorder.NewOrderItem(
		domainorder.ProductIDFrom("sku-001"),
		"sku-001",
		domainorder.NewMoney(9.99),
		1,
	)
	order.AddItem(item)
	return order, nil
}

func (r *Repository) CreateOrder(o *domainorder.Order) error {
	// TODO: convert to OrderDO and INSERT.
	slog.Info("createOrder", "orderId", o.OrderID().Value(), "total", o.TotalAmount())
	return nil
}

func (r *Repository) OrderPay(o *domainorder.Order) error {
	// TODO: UPDATE orders SET status = PAID WHERE id = ?
	slog.Info("orderPay", "orderId", o.OrderID().Value(), "status", o.Status())
	return nil
}
