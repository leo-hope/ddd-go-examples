package product

import "github.com/leo-hope/ddd-go/common"

type CreatedEvent struct {
	common.BaseEvent
	ProductID string
}

func NewCreatedEvent(productID string) *CreatedEvent {
	return &CreatedEvent{BaseEvent: common.NewBaseEvent(), ProductID: productID}
}
func (e *CreatedEvent) Tag() string { return "product.created" }

type UpdatedEvent struct {
	common.BaseEvent
	ProductID string
}

func NewUpdatedEvent(productID string) *UpdatedEvent {
	return &UpdatedEvent{BaseEvent: common.NewBaseEvent(), ProductID: productID}
}
func (e *UpdatedEvent) Tag() string { return "product.updated" }

type ActivatedEvent struct {
	common.BaseEvent
	ProductID string
}

func NewActivatedEvent(productID string) *ActivatedEvent {
	return &ActivatedEvent{BaseEvent: common.NewBaseEvent(), ProductID: productID}
}
func (e *ActivatedEvent) Tag() string { return "product.activated" }

type DeactivatedEvent struct {
	common.BaseEvent
	ProductID string
}

func NewDeactivatedEvent(productID string) *DeactivatedEvent {
	return &DeactivatedEvent{BaseEvent: common.NewBaseEvent(), ProductID: productID}
}
func (e *DeactivatedEvent) Tag() string { return "product.deactivated" }

type RemovedEvent struct {
	common.BaseEvent
	ProductID string
}

func NewRemovedEvent(productID string) *RemovedEvent {
	return &RemovedEvent{BaseEvent: common.NewBaseEvent(), ProductID: productID}
}
func (e *RemovedEvent) Tag() string { return "product.removed" }
