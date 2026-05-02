package product

import (
	"crypto/rand"
	"fmt"
	"log/slog"

	domainproduct "github.com/leo-hope/ddd-go-examples/domain/product"
	"github.com/leo-hope/ddd-go/common"
)

// Repository is the infrastructure implementation of domain/product.Repository.
// All persistence calls are stubbed with log statements; replace with real DB
// calls (e.g. GORM, sqlx) in production.
type Repository struct {
	converter *Converter
}

func NewRepository(converter *Converter) *Repository {
	return &Repository{converter: converter}
}

func (r *Repository) NextID() string { return newUUID() }

func (r *Repository) Save(p *domainproduct.Product) error {
	do := r.converter.Serialize(p)
	// TODO: call DB mapper — INSERT INTO products ...
	slog.Info("save product", "id", do.ID, "name", do.Name)
	return nil
}

func (r *Repository) FindByID(id string) (*domainproduct.Product, error) {
	// TODO: call DB mapper — SELECT * FROM products WHERE id = ?
	// Stub: return a synthetic product so the demo handlers work.
	slog.Info("findByID product", "id", id)
	p := domainproduct.Load(id, "test-product", "test description",
		domainproduct.StatusActive, false, "system", "system", 1)
	return p, nil
}

func (r *Repository) Update(p *domainproduct.Product) error {
	do := r.converter.Serialize(p)
	// TODO: call DB mapper — UPDATE products SET ...
	slog.Info("update product", "id", do.ID)
	return nil
}

func (r *Repository) Deactivate(p *domainproduct.Product) error {
	slog.Info("deactivate product", "id", p.ProductID())
	return nil
}

func (r *Repository) Activate(p *domainproduct.Product) error {
	slog.Info("activate product", "id", p.ProductID())
	return nil
}

func (r *Repository) Remove(p *domainproduct.Product) error {
	slog.Info("remove product", "id", p.ProductID(), "operator", p.Operator())
	// Demo of optimistic-lock check:
	rowsAffected := 1 // would come from UPDATE ... WHERE concurrency_version = ?
	return common.CheckRowsAffected(rowsAffected, "product may have been concurrently modified")
}

func (r *Repository) Query(q domainproduct.Query) (common.PagingResult[*domainproduct.Product], error) {
	slog.Info("query products", "name", q.Name, "pageNum", q.PageNum)
	stub := domainproduct.Load("1", "test-product", "test description",
		domainproduct.StatusActive, false, "", "", 0)
	return common.PagingSuccess([]*domainproduct.Product{stub}, 1, 1, q.PageNum), nil
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
