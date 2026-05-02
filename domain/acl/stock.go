package acl

// StockService is the ACL gateway to the inventory/stock bounded context.
type StockService interface {
	LockStock(orderID, skuID string, quantity int) error
}
