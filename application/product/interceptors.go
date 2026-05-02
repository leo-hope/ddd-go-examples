package product

import (
	"context"
	"log/slog"

	"github.com/leo-hope/ddd-go/core"
)

// CreateProductInterceptor is the first interceptor in the chain for CreateProductCommand (Order=1).
type CreateProductInterceptor struct {
	core.CommandInterceptorBase
}

func NewCreateProductInterceptor() *CreateProductInterceptor {
	return &CreateProductInterceptor{
		CommandInterceptorBase: core.NewInterceptorBase[*CreateProductCommand](1),
	}
}

func (i *CreateProductInterceptor) BeforeHandle(_ context.Context, cmd any) error {
	slog.Info("CreateProductInterceptor before", "cmd", cmd)
	return nil
}

func (i *CreateProductInterceptor) AfterHandle(_ context.Context, _ any, result any) error {
	slog.Info("CreateProductInterceptor after", "result", result)
	return nil
}

// Order2CreateProductInterceptor is the second interceptor for CreateProductCommand (Order=2).
type Order2CreateProductInterceptor struct {
	core.CommandInterceptorBase
}

func NewOrder2CreateProductInterceptor() *Order2CreateProductInterceptor {
	return &Order2CreateProductInterceptor{
		CommandInterceptorBase: core.NewInterceptorBase[*CreateProductCommand](2),
	}
}

func (i *Order2CreateProductInterceptor) BeforeHandle(_ context.Context, cmd any) error {
	slog.Info("Order2CreateProductInterceptor before", "cmd", cmd)
	return nil
}

func (i *Order2CreateProductInterceptor) AfterHandle(_ context.Context, _ any, result any) error {
	slog.Info("Order2CreateProductInterceptor after", "result", result)
	return nil
}
