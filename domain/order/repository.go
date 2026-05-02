package order

// Repository defines the persistence contract for the Order aggregate.
type Repository interface {
	GetOrder(orderID string) (*Order, error)
	CreateOrder(o *Order) error
	OrderPay(o *Order) error
}
