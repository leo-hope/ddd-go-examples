package product

import (
	"context"
	"reflect"

	domainproduct "github.com/leo-hope/ddd-go-examples/domain/product"
	"github.com/leo-hope/ddd-go/common"
	"github.com/leo-hope/ddd-go/core"
)

// ── CreateProduct ─────────────────────────────────────────────────────────────

type CreateProductHandler struct {
	repo     domainproduct.Repository
	svc      *domainproduct.DomainService
	eventBus core.EventBus
}

func NewCreateProductHandler(repo domainproduct.Repository, svc *domainproduct.DomainService, bus core.EventBus) *CreateProductHandler {
	return &CreateProductHandler{repo: repo, svc: svc, eventBus: bus}
}

func (h *CreateProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*CreateProductCommand)(nil))
}

func (h *CreateProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
	c := cmd.(*CreateProductCommand)
	productID := h.repo.NextID()
	p, err := h.svc.CreateProduct(productID, c.Name, c.Description)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	if err := h.repo.Save(p); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	h.eventBus.Publish(ctx, domainproduct.NewCreatedEvent(productID))
	return common.Success(productID), nil
}

// ── UpdateProduct ─────────────────────────────────────────────────────────────

type UpdateProductHandler struct {
	repo     domainproduct.Repository
	eventBus core.EventBus
}

func NewUpdateProductHandler(repo domainproduct.Repository, bus core.EventBus) *UpdateProductHandler {
	return &UpdateProductHandler{repo: repo, eventBus: bus}
}

func (h *UpdateProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*UpdateProductCommand)(nil))
}

func (h *UpdateProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
	c := cmd.(*UpdateProductCommand)
	p, err := h.repo.FindByID(c.ProductID)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	if p == nil || p.IsDeleted() {
		return common.FailureFrom[string](domainproduct.ErrNotExists), nil
	}
	p.Update(c.Name, c.Description)
	if err := h.repo.Update(p); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	h.eventBus.Publish(ctx, domainproduct.NewUpdatedEvent(c.ProductID))
	return common.Success(c.ProductID), nil
}

// ── GetProduct ────────────────────────────────────────────────────────────────

type GetProductHandler struct {
	repo      domainproduct.Repository
	assembler *Assembler
}

func NewGetProductHandler(repo domainproduct.Repository, assembler *Assembler) *GetProductHandler {
	return &GetProductHandler{repo: repo, assembler: assembler}
}

func (h *GetProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*GetProductCommand)(nil))
}

func (h *GetProductHandler) Handle(_ context.Context, cmd any) (any, error) {
	c := cmd.(*GetProductCommand)
	p, err := h.repo.FindByID(c.ProductID)
	if err != nil {
		return common.FailureFrom[ProductDTO](common.ErrSystem), nil
	}
	if p == nil || p.IsDeleted() {
		return common.FailureFrom[ProductDTO](domainproduct.ErrNotExists), nil
	}
	dto := h.assembler.Assemble(p)
	return common.Success(dto), nil
}

// ── QueryProduct ──────────────────────────────────────────────────────────────

type QueryProductHandler struct {
	repo      domainproduct.Repository
	assembler *Assembler
}

func NewQueryProductHandler(repo domainproduct.Repository, assembler *Assembler) *QueryProductHandler {
	return &QueryProductHandler{repo: repo, assembler: assembler}
}

func (h *QueryProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*QueryProductCommand)(nil))
}

func (h *QueryProductHandler) Handle(_ context.Context, cmd any) (any, error) {
	c := cmd.(*QueryProductCommand)
	c.AdjustIfNecessary()
	q := domainproduct.Query{
		ProductID: c.ProductID,
		Name:      c.Name,
		PageNum:   c.PageNum,
		PageSize:  c.PageSize,
	}
	paged, err := h.repo.Query(q)
	if err != nil {
		return common.PagingFailure[ProductDTO](common.ErrSystem), nil
	}
	dtos := make([]ProductDTO, 0, len(paged.Data))
	for _, p := range paged.Data {
		dtos = append(dtos, h.assembler.Assemble(p))
	}
	return common.PagingSuccess(dtos, paged.Total, paged.Pages, paged.PageNum), nil
}

// ── ActivateProduct ───────────────────────────────────────────────────────────

type ActivateProductHandler struct {
	repo     domainproduct.Repository
	eventBus core.EventBus
}

func NewActivateProductHandler(repo domainproduct.Repository, bus core.EventBus) *ActivateProductHandler {
	return &ActivateProductHandler{repo: repo, eventBus: bus}
}

func (h *ActivateProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*ActivateProductCommand)(nil))
}

func (h *ActivateProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
	c := cmd.(*ActivateProductCommand)
	p, err := h.repo.FindByID(c.ProductID)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	if p == nil || p.IsDeleted() {
		return common.FailureFrom[string](domainproduct.ErrNotExists), nil
	}
	p.Activate(c.Operator)
	if err := h.repo.Activate(p); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	h.eventBus.Publish(ctx, domainproduct.NewActivatedEvent(c.ProductID))
	return common.Success(c.ProductID), nil
}

// ── DeactivateProduct ─────────────────────────────────────────────────────────

type DeactivateProductHandler struct {
	repo     domainproduct.Repository
	eventBus core.EventBus
}

func NewDeactivateProductHandler(repo domainproduct.Repository, bus core.EventBus) *DeactivateProductHandler {
	return &DeactivateProductHandler{repo: repo, eventBus: bus}
}

func (h *DeactivateProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*DeactivateProductCommand)(nil))
}

func (h *DeactivateProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
	c := cmd.(*DeactivateProductCommand)
	p, err := h.repo.FindByID(c.ProductID)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	if p == nil || p.IsDeleted() {
		return common.FailureFrom[string](domainproduct.ErrNotExists), nil
	}
	p.Deactivate(c.Operator)
	if err := h.repo.Deactivate(p); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	h.eventBus.Publish(ctx, domainproduct.NewDeactivatedEvent(c.ProductID))
	return common.Success(c.ProductID), nil
}

// ── RemoveProduct ─────────────────────────────────────────────────────────────

type RemoveProductHandler struct {
	repo     domainproduct.Repository
	eventBus core.EventBus
}

func NewRemoveProductHandler(repo domainproduct.Repository, bus core.EventBus) *RemoveProductHandler {
	return &RemoveProductHandler{repo: repo, eventBus: bus}
}

func (h *RemoveProductHandler) SupportCommand() reflect.Type {
	return reflect.TypeOf((*RemoveProductCommand)(nil))
}

func (h *RemoveProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
	c := cmd.(*RemoveProductCommand)
	p, err := h.repo.FindByID(c.ProductID)
	if err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	if p == nil || p.IsDeleted() {
		return common.FailureFrom[string](domainproduct.ErrNotExists), nil
	}
	p.Remove(c.Operator)
	if err := h.repo.Remove(p); err != nil {
		return common.FailureFrom[string](common.ErrSystem), nil
	}
	h.eventBus.Publish(ctx, domainproduct.NewRemovedEvent(c.ProductID))
	return common.Success(c.ProductID), nil
}
