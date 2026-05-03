
* [架构风格](#架构风格)
* [DEMO](#demo)
* [使用方式](#使用方式)
* [重要组件介绍](#重要组件介绍)
   * [Command（命令）](#command命令)
   * [Event（事件）](#event事件)
   * [CommandBus（命令总线）](#commandbus命令总线)
   * [EventBus（事件总线）](#eventbus事件总线)
   * [CommandHandler（命令处理器）](#commandhandler命令处理器)
   * [CommandInterceptor（命令拦截器）](#commandinterceptor命令拦截器)
   * [CommandValidator（命令验证器）](#commandvalidator命令验证器)
   * [Assembler（组装器）](#assembler组装器)
   * [Converter（转换器）](#converter转换器)
   * [ConcurrencyConflicts（并发校验工具）](#concurrencyconflicts并发校验工具)
* [参考](#参考)

### 架构风格
结合了[整洁架构风格](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)、CQRS风格以及分层架构风格，并采用依赖原则分4层，如下：
* adapter 接口适配层（适配 net/http 等协议）
* application 应用层（实现用例的地方，eg：电商场景里的用户下单、商家发布商品等等）
* domain 领域层（写领域逻辑的地方，eg：电商场景里的用户下单包含订单逻辑、商品逻辑、以及优惠逻辑等）
* infra 基础层（放 Cache、MQ 框架、数据库持久实现等的地方）

各模块详细拆解：
```
adapter/      → HTTP handlers（将 HTTP 请求翻译为 Command/DTO）
application/  → 用例实现（命令处理器、校验器、拦截器、事件处理器）
domain/       → 业务逻辑（聚合根、值对象、仓储接口、ACL 接口、领域事件）
infra/        → 基础设施实现（仓储、ACL 适配器、MQ、Cache）
bootstrap/    → 依赖注入装配（构建完整对象图）
```

依赖方向：adapter → application → domain ← infra，domain 不依赖任何外层。

### DEMO
* 启动服务
```bash
go run ./bootstrap/cmd/main.go
```

* 创建一个商品
```bash
curl -H "Content-Type:application/json" -X POST http://localhost:8080/product/create \
  --data '{"Name":"test","Description":"test description"}'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.createProduct`

* 获取商品信息
```bash
curl -H "Content-Type:application/json" -X GET 'http://localhost:8080/product/get?productId=1'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.getProduct`

* 分页查询商品信息
```bash
curl -H "Content-Type:application/json" -X GET 'http://localhost:8080/product/query?name=test&pageNum=1&pageSize=10'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.queryProducts`

* 修改商品
```bash
curl -H "Content-Type:application/json" -X POST http://localhost:8080/product/update \
  --data '{"ProductID":"1","Name":"test","Description":"test description"}'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.updateProduct`

* 禁用商品
```bash
curl -H "Content-Type:application/json" -X POST 'http://localhost:8080/product/deactivate?productId=1&operator=admin'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.deactivateProduct`

* 启用商品
```bash
curl -H "Content-Type:application/json" -X POST 'http://localhost:8080/product/activate?productId=1&operator=admin'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.activateProduct`

* 删除商品
```bash
curl -H "Content-Type:application/json" -X POST 'http://localhost:8080/product/delete?productId=1&operator=admin'
```
代码路径：`adapter/http/product_controller.go` → `ProductHandler.deleteProduct`

### 使用方式

引入依赖（`go.mod`）：
```
require github.com/leo-hope/ddd-go v0.0.2
```

在 `bootstrap/wire.go` 中手动装配所有层：
```go
func NewApp() *App {
    // 基础设施
    productRepo := infraproduct.NewRepository(infraproduct.NewConverter())
    eventBus := core.NewEventBus()

    // 注册 EventHandler
    eventBus.RegisterHandler(appproduct.NewProductCreatedEventHandler())

    // 注册 CommandHandler 并初始化 CommandBus
    productBus := core.NewCommandBus()
    productBus.RegisterHandler(appproduct.NewCreateProductHandler(productRepo, domainSvc, eventBus))
    productBus.RegisterInterceptor(appproduct.NewCreateProductInterceptor())
    productBus.RegisterValidator(&appproduct.CreateProductCommandValidator{})
    productBus.Init()

    return &App{
        ProductSvc: appproduct.NewProductAppService(productBus),
    }
}
```

在 `bootstrap/cmd/main.go` 中启动 HTTP 服务：
```go
func main() {
    app := bootstrap.NewApp()
    mux := bootstrap.NewHTTPServer(app)
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### 重要组件介绍

* ##### Command（命令）
一个 Command 对应一个用例的请求数据，通过嵌入 `common.BaseCommand[R]` 携带返回类型信息。
```go
type CreateProductCommand struct {
    common.BaseCommand[common.Result[string]]
    Name        string
    Description string
}
```

* ##### Event（事件）
表示一个领域事件，用例完成后由 `EventBus` 发布，通过 `Tag()` 方法路由到对应的 `EventHandler`。
```go
type CreatedEvent struct {
    common.BaseEvent
    ProductID string
}

func (e *CreatedEvent) Tag() string { return "product.created" }
```

* ##### CommandBus（命令总线）
将 Command 分发到对应的 `CommandHandler` 处理业务，支持拦截器链和校验器。
```go
type ProductAppService struct {
    bus core.CommandBus
}

func (s *ProductAppService) CreateProduct(ctx context.Context, cmd *CreateProductCommand) (common.Result[string], error) {
    result, err := core.Dispatch[common.Result[string]](ctx, s.bus, cmd)
    if err != nil {
        return absorbErr[string](err)
    }
    return result, nil
}
```

* ##### EventBus（事件总线）
用来发布领域事件，由 `EventHandler` 订阅并处理。
```go
type CreateProductHandler struct { /* ... */ }

func (h *CreateProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
    // 业务逻辑 ...
    h.eventBus.Publish(ctx, domainproduct.NewCreatedEvent(productID))
    return common.Success(productID), nil
}
```

EventHandler 订阅事件：
```go
type ProductCreatedEventHandler struct {
    core.BaseEventHandler[*domainproduct.CreatedEvent]
}

func (h *ProductCreatedEventHandler) Handle(_ context.Context, event common.Event) error {
    ev := event.(*domainproduct.CreatedEvent)
    slog.Info("received ProductCreatedEvent", "productId", ev.ProductID)
    return nil
}
```

* ##### CommandHandler（命令处理器）
实现用例，一个 Command 对应一个 CommandHandler，通过 `SupportCommand()` 声明处理的命令类型。
```go
type CreateProductHandler struct {
    repo     domainproduct.Repository
    svc      *domainproduct.DomainService
    eventBus core.EventBus
}

func (h *CreateProductHandler) SupportCommand() reflect.Type {
    return reflect.TypeOf((*CreateProductCommand)(nil))
}

func (h *CreateProductHandler) Handle(ctx context.Context, cmd any) (any, error) {
    c := cmd.(*CreateProductCommand)
    // 业务逻辑 ...
    return common.Success(productID), nil
}
```

* ##### CommandInterceptor（命令拦截器）
拦截 Command，支持多个拦截器按 Order 顺序处理同一个 Command。
```go
type CreateProductInterceptor struct {
    core.CommandInterceptorBase
}

func NewCreateProductInterceptor() *CreateProductInterceptor {
    return &CreateProductInterceptor{
        CommandInterceptorBase: core.NewInterceptorBase[*CreateProductCommand](1), // Order=1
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
```

* ##### CommandValidator（命令验证器）
在 Handler 执行前校验 Command 参数完整性或业务前置条件。
```go
type CreateProductCommandValidator struct{}

func (v *CreateProductCommandValidator) SupportType() reflect.Type {
    return reflect.TypeOf((*CreateProductCommand)(nil))
}

func (v *CreateProductCommandValidator) Validate(_ context.Context, cmd any) error {
    c := cmd.(*CreateProductCommand)
    if c.Name == "" {
        return common.NewBizError(common.ErrParams, "name is required")
    }
    if len(c.Name) > 10 {
        return common.NewBizError(common.ErrParams, "name must be 10 characters or fewer")
    }
    return nil
}
```

* ##### Assembler（组装器）
将领域实体对象转换成 DTO 后返回给外部使用，将领域对象封装在内部。
```go
type Assembler struct{}

func (a *Assembler) Assemble(p *domainproduct.Product) ProductDTO {
    return ProductDTO{
        ProductID:   p.ProductID(),
        Name:        p.Name(),
        Description: p.Description(),
        Status:      int(p.Status()),
        Deleted:     p.IsDeleted(),
    }
}
```

* ##### Converter（转换器）
实现领域实体对象和数据对象（DO）之间的双向转换。
```go
type Converter struct{}

func (c *Converter) Serialize(p *domainproduct.Product) *ProductDO {
    return &ProductDO{
        ID:          p.ProductID(),
        Name:        p.Name(),
        Description: p.Description(),
        Status:      int(p.Status()),
    }
}

func (c *Converter) Deserialize(do *ProductDO) *domainproduct.Product {
    return domainproduct.Load(do.ID, do.Name, do.Description,
        domainproduct.Status(do.Status), do.Deleted, do.Creator, do.Operator, 0)
}
```

* ##### ConcurrencyConflicts（并发校验工具）
用来判断修改数据时是否产生了并发冲突（乐观锁），通过检查 DB 受影响行数实现。
```go
func (r *Repository) Remove(p *domainproduct.Product) error {
    // UPDATE products SET deleted=1 WHERE id=? AND concurrency_version=?
    rowsAffected := db.Exec("...", p.ProductID(), p.ConcurrencyVersion())
    return common.CheckRowsAffected(rowsAffected, "product may have been concurrently modified")
}
```
`common.CheckRowsAffected` 在 `rowsAffected != 1` 时返回并发冲突错误，调用方无需手动判断。

### 参考
* [整洁架构](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
* [Alibaba COLA](https://github.com/alibaba/COLA)
* [AxonFramework](https://github.com/AxonFramework/AxonFramework)
* [ddd-go（核心库）](https://github.com/leo-hope/ddd-go)
* Java 版本 [ddd](https://github.com/leo-hope/ddd)
