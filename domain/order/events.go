package order

import "github.com/leo-hope/ddd-go/common"

type CreatedEvent struct {
	common.BaseEvent
	OrderID string
}

func NewCreatedEvent(orderID string) *CreatedEvent {
	return &CreatedEvent{BaseEvent: common.NewBaseEvent(), OrderID: orderID}
}
func (e *CreatedEvent) Tag() string { return "order.created" }
