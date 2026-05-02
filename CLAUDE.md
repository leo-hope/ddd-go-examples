# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run all tests
go test ./...

# Run a single test
go test ./bootstrap/... -run TestProductCreate

# Build
go build ./...

# Lint (if golangci-lint is installed)
golangci-lint run
```

## Module

```
github.com/leo-hope/ddd-go-examples
```

Depends on `github.com/leo-hope/ddd-go` (v0.0.2) for base DDD primitives: `CommandBus`, `EventBus`, `BaseCommand`, `BaseEvent`, `common.Result[T]`.

## Architecture

Hexagonal (ports & adapters) architecture with DDD layering:

```
adapter/      → HTTP handlers (translate HTTP ↔ Commands/DTOs)
application/  → Use cases (command handlers, validators, interceptors, event handlers)
domain/       → Business logic (aggregates, value objects, repository interfaces, ACL interfaces, events)
infra/        → Infrastructure implementations (repositories, ACL adapters, MQ, cache)
bootstrap/    → Dependency injection wiring (constructs the full object graph)
```

### Bounded Contexts

**Order** — order lifecycle with a state machine: `CREATED → CONFIRMED → PAID → SHIPPED → DELIVERED/CANCELLED`. Key invariants: buyer ≠ seller, 1–100 items per line, at least one item. Uses direct handler injection in `OrderAppService` (no CommandBus).

**Product** — product catalog with soft-delete (`deleted` flag), status toggling (active/inactive), and optimistic locking (`concurrencyVersion`). Uses `CommandBus` dispatch in `ProductAppService`.

### Layer Rules

- **Domain** defines repository and ACL interfaces; it never imports infra or application packages.
- **Application** orchestrates domain objects and calls ACL interfaces; it does not import infra directly.
- **Infra** implements domain interfaces; converters (`infra/product/converter.go`) translate between domain aggregates and data/persistence objects.
- **Bootstrap** (`bootstrap/wire.go`) is the only place that wires all layers together.

### Key Patterns

**Two command dispatch styles** — the repo intentionally shows both:
- `ProductAppService`: routes all commands through `core.CommandBus`, enabling validators and interceptors per command type.
- `OrderAppService`: injects handlers directly without a CommandBus.

**Result envelope** — all handlers return `common.Result[T]` (never raw errors at the application boundary). `ApplicationService` catches `BizError` and converts it to a failed Result so HTTP handlers always receive `(Result, nil)`.

**Value objects** — `Money` is stored as cents (integer) to avoid float precision issues. IDs (`OrderID`, `ProductID`, etc.) are strongly typed.

**Anti-Corruption Layer (ACL)** — `domain/acl/` holds interfaces for external services (`MarketingService.CalcPrice`, `StockService.LockStock`). Implementations live in `infra/acl/`. The ACL pattern prevents external bounded contexts from leaking into the domain model.

**Domain events** — aggregates produce events (e.g., `CreatedEvent`, `UpdatedEvent`) that are published via `core.EventBus` from application handlers. Event handlers in the application layer react to these.

**Interceptor chain** — product command handling demonstrates ordered interceptors (`CreateProductInterceptor`, `Order2CreateProductInterceptor`) wrapping handlers before/after execution.
