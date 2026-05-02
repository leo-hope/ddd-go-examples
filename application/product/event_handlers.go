package product

import (
	"context"
	"log/slog"

	domainproduct "github.com/leo-hope/ddd-go-examples/domain/product"
	"github.com/leo-hope/ddd-go/common"
	"github.com/leo-hope/ddd-go/core"
)

// ProductCreatedEventHandler reacts to product creation events.
type ProductCreatedEventHandler struct {
	core.BaseEventHandler[*domainproduct.CreatedEvent]
}

func NewProductCreatedEventHandler() *ProductCreatedEventHandler {
	h := &ProductCreatedEventHandler{}
	h.BaseEventHandler = core.NewBaseEventHandler[*domainproduct.CreatedEvent]()
	return h
}

func (h *ProductCreatedEventHandler) Handle(_ context.Context, event common.Event) error {
	ev := event.(*domainproduct.CreatedEvent)
	slog.Info("received ProductCreatedEvent", "productId", ev.ProductID)
	return nil
}

// ProductUpdatedEventHandler reacts to product update events.
type ProductUpdatedEventHandler struct {
	core.BaseEventHandler[*domainproduct.UpdatedEvent]
}

func NewProductUpdatedEventHandler() *ProductUpdatedEventHandler {
	h := &ProductUpdatedEventHandler{}
	h.BaseEventHandler = core.NewBaseEventHandler[*domainproduct.UpdatedEvent]()
	return h
}

func (h *ProductUpdatedEventHandler) Handle(_ context.Context, event common.Event) error {
	ev := event.(*domainproduct.UpdatedEvent)
	slog.Info("received ProductUpdatedEvent", "productId", ev.ProductID)
	return nil
}
