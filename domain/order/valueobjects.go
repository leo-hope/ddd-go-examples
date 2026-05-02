package order

import (
	"crypto/rand"
	"fmt"
)

// OrderStatus is the lifecycle state of an order.
type OrderStatus int

const (
	StatusCreated   OrderStatus = 1
	StatusConfirmed OrderStatus = 2
	StatusPaid      OrderStatus = 3
	StatusShipped   OrderStatus = 4
	StatusDelivered OrderStatus = 5
	StatusCancelled OrderStatus = 6
)

func (s OrderStatus) String() string {
	switch s {
	case StatusCreated:
		return "CREATED"
	case StatusConfirmed:
		return "CONFIRMED"
	case StatusPaid:
		return "PAID"
	case StatusShipped:
		return "SHIPPED"
	case StatusDelivered:
		return "DELIVERED"
	case StatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// OrderID is the value object for order identity.
type OrderID struct{ value string }

func NewOrderID() OrderID          { return OrderID{value: newUUID()} }
func OrderIDFrom(s string) OrderID { return OrderID{value: s} }
func (id OrderID) Value() string   { return id.value }
func (id OrderID) String() string  { return id.value }

// OrderItemID is the value object for an order-item identity.
type OrderItemID struct{ value string }

func NewOrderItemID() OrderItemID    { return OrderItemID{value: newUUID()} }
func (id OrderItemID) Value() string { return id.value }

// ProductID references a product within the order bounded context.
type ProductID struct{ value string }

func ProductIDFrom(s string) ProductID { return ProductID{value: s} }
func (id ProductID) Value() string     { return id.value }

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
