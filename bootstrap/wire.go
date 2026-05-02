// Package bootstrap wires all layers together and exposes application services
// ready for use by HTTP handlers or tests.
package bootstrap

import (
	"net/http"

	httphandler "github.com/leo-hope/ddd-go-examples/adapter/http"
	apporder "github.com/leo-hope/ddd-go-examples/application/order"
	appproduct "github.com/leo-hope/ddd-go-examples/application/product"
	"github.com/leo-hope/ddd-go-examples/domain/order"
	domainproduct "github.com/leo-hope/ddd-go-examples/domain/product"
	infraacl "github.com/leo-hope/ddd-go-examples/infra/acl"
	infraorder "github.com/leo-hope/ddd-go-examples/infra/order"
	infraproduct "github.com/leo-hope/ddd-go-examples/infra/product"
	"github.com/leo-hope/ddd-go/core"
)

// App holds all wired application services.
type App struct {
	ProductSvc *appproduct.ProductAppService
	OrderSvc   *apporder.OrderAppService
}

// NewApp constructs and wires the full application.
func NewApp() *App {
	// ── Infrastructure ────────────────────────────────────────────────────────
	productConverter := infraproduct.NewConverter()
	productRepo := infraproduct.NewRepository(productConverter)
	orderRepo := infraorder.NewRepository()

	stockSvc := infraacl.NewStockService()
	marketingSvc := infraacl.NewMarketingService()

	// ── Domain services ───────────────────────────────────────────────────────
	productDomainSvc := domainproduct.NewDomainService()
	orderDomainSvc := order.NewDomainService()

	// ── Event bus ─────────────────────────────────────────────────────────────
	eventBus := core.NewEventBus()
	createdHandler := appproduct.NewProductCreatedEventHandler()
	updatedHandler := appproduct.NewProductUpdatedEventHandler()
	eventBus.RegisterHandler(createdHandler)
	eventBus.RegisterHandler(updatedHandler)

	// ── Product command bus ───────────────────────────────────────────────────
	assembler := appproduct.NewAssembler()

	productBus := core.NewCommandBus()
	productBus.RegisterHandler(appproduct.NewCreateProductHandler(productRepo, productDomainSvc, eventBus))
	productBus.RegisterHandler(appproduct.NewUpdateProductHandler(productRepo, eventBus))
	productBus.RegisterHandler(appproduct.NewGetProductHandler(productRepo, assembler))
	productBus.RegisterHandler(appproduct.NewQueryProductHandler(productRepo, assembler))
	productBus.RegisterHandler(appproduct.NewActivateProductHandler(productRepo, eventBus))
	productBus.RegisterHandler(appproduct.NewDeactivateProductHandler(productRepo, eventBus))
	productBus.RegisterHandler(appproduct.NewRemoveProductHandler(productRepo, eventBus))

	productBus.RegisterInterceptor(appproduct.NewCreateProductInterceptor())
	productBus.RegisterInterceptor(appproduct.NewOrder2CreateProductInterceptor())
	productBus.RegisterValidator(&appproduct.CreateProductCommandValidator{})
	productBus.Init()

	// ── Order handlers (injected directly, not via bus) ───────────────────────
	createOrderHandler := apporder.NewCreateOrderHandler(orderRepo, orderDomainSvc, stockSvc, marketingSvc, eventBus)
	orderPayHandler := apporder.NewOrderPayHandler(orderRepo)

	return &App{
		ProductSvc: appproduct.NewProductAppService(productBus),
		OrderSvc:   apporder.NewOrderAppService(createOrderHandler, orderPayHandler),
	}
}

// NewHTTPServer registers all routes on a new ServeMux and returns it.
func NewHTTPServer(app *App) *http.ServeMux {
	mux := http.NewServeMux()
	httphandler.NewProductHandler(app.ProductSvc).RegisterRoutes(mux)
	httphandler.NewOrderHandler(app.OrderSvc).RegisterRoutes(mux)
	return mux
}
