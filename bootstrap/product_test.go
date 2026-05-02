package bootstrap_test

import (
	"context"
	"testing"

	apporder "github.com/leo-hope/ddd-go-examples/application/order"
	appproduct "github.com/leo-hope/ddd-go-examples/application/product"
	"github.com/leo-hope/ddd-go-examples/bootstrap"
	"github.com/leo-hope/ddd-go/common"
)

var (
	app = bootstrap.NewApp()
	ctx = context.Background()
)

func TestCreateProductOK(t *testing.T) {
	cmd := &appproduct.CreateProductCommand{Name: "test", Description: "demo"}
	result, err := app.ProductSvc.CreateProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d msg=%s", result.Code, result.Message)
	}
	if result.Data == "" {
		t.Fatal("expected a non-empty productId")
	}
}

func TestCreateProductNameTooLong(t *testing.T) {
	cmd := &appproduct.CreateProductCommand{Name: "testfffffffffff", Description: "demo"}
	result, err := app.ProductSvc.CreateProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Code != common.CodeParamsError {
		t.Fatalf("expected PARAMS_ERROR (%d), got %d", common.CodeParamsError, result.Code)
	}
}

func TestCreateProductNameEmpty(t *testing.T) {
	cmd := &appproduct.CreateProductCommand{Name: "", Description: "demo"}
	result, err := app.ProductSvc.CreateProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Code != common.CodeParamsError {
		t.Fatalf("expected PARAMS_ERROR (%d), got %d", common.CodeParamsError, result.Code)
	}
}

func TestDeactivateProductOK(t *testing.T) {
	cmd := &appproduct.DeactivateProductCommand{ProductID: "3333333333", Operator: "test"}
	result, err := app.ProductSvc.DeactivateProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d", result.Code)
	}
	if result.Data == "" {
		t.Fatal("expected productId in result")
	}
}

func TestActivateProductOK(t *testing.T) {
	cmd := &appproduct.ActivateProductCommand{ProductID: "3333333333", Operator: "test"}
	result, err := app.ProductSvc.ActivateProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d", result.Code)
	}
}

func TestRemoveProductOK(t *testing.T) {
	cmd := &appproduct.RemoveProductCommand{ProductID: "3333333333", Operator: "test"}
	result, err := app.ProductSvc.RemoveProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d", result.Code)
	}
}

func TestQueryProductsOK(t *testing.T) {
	cmd := &appproduct.QueryProductCommand{Name: "test"}
	cmd.PageNum = 1
	cmd.PageSize = 20
	result, err := app.ProductSvc.QueryProducts(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d", result.Code)
	}
	if len(result.Data) == 0 {
		t.Fatal("expected at least one product in query result")
	}
}

func TestGetProductOK(t *testing.T) {
	cmd := &appproduct.GetProductCommand{ProductID: "product-1"}
	result, err := app.ProductSvc.GetProduct(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d", result.Code)
	}
	if result.Data.ProductID == "" {
		t.Fatal("expected non-empty productId in DTO")
	}
}

func TestCreateOrderOK(t *testing.T) {
	cmd := &apporder.CreateOrderCommand{
		BuyerID:     "buyer-1",
		SellerID:    "seller-1",
		SkuID:       "sku-001",
		SkuQuantity: 2,
		SkuPrice:    9.99,
	}
	result, err := app.OrderSvc.CreateOrder(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d msg=%s", result.Code, result.Message)
	}
	if result.Data == "" {
		t.Fatal("expected non-empty orderId")
	}
}

func TestOrderPayOK(t *testing.T) {
	cmd := &apporder.OrderPayCommand{OrderID: "order-abc-123"}
	result, err := app.OrderSvc.OrderPay(ctx, cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess() {
		t.Fatalf("expected success, got code=%d msg=%s", result.Code, result.Message)
	}
}
