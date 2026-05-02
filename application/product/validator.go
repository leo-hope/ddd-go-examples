package product

import (
	"context"
	"reflect"

	"github.com/leo-hope/ddd-go/common"
)

// CreateProductCommandValidator validates CreateProductCommand before the handler runs.
type CreateProductCommandValidator struct{}

func (v *CreateProductCommandValidator) SupportType() reflect.Type {
	return reflect.TypeOf((*CreateProductCommand)(nil))
}

func (v *CreateProductCommandValidator) Validate(_ context.Context, cmd any) error {
	c, ok := cmd.(*CreateProductCommand)
	if !ok {
		return nil
	}
	if c.Name == "" {
		return common.NewBizError(common.ErrParams, "name is required")
	}
	if len(c.Name) > 10 {
		return common.NewBizError(common.ErrParams, "name must be 10 characters or fewer")
	}
	return nil
}
