package acl

import "log/slog"

// StockServiceImpl calls the external inventory bounded context.
type StockServiceImpl struct{}

func NewStockService() *StockServiceImpl { return &StockServiceImpl{} }

func (s *StockServiceImpl) LockStock(orderID, skuID string, quantity int) error {
	// TODO: call inventory service to reserve stock.
	slog.Info("lockStock", "orderId", orderID, "skuId", skuID, "quantity", quantity)
	return nil
}
