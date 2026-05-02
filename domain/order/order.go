package order

import (
	"errors"
	"time"
)

// Order is the aggregate root for the order bounded context.
// State transitions are strictly enforced by the state machine methods.
type Order struct {
	orderID     OrderID
	title       string
	buyerID     string
	sellerID    string
	items       []*OrderItem
	totalAmount Money
	status      OrderStatus
	createdAt   time.Time
	updatedAt   time.Time
}

func NewOrder(orderID OrderID) *Order {
	now := time.Now()
	return &Order{
		orderID:   orderID,
		status:    StatusCreated,
		createdAt: now,
		updatedAt: now,
	}
}

func (o *Order) OrderID() OrderID     { return o.orderID }
func (o *Order) Title() string        { return o.title }
func (o *Order) BuyerID() string      { return o.buyerID }
func (o *Order) SellerID() string     { return o.sellerID }
func (o *Order) Items() []*OrderItem  { return o.items }
func (o *Order) TotalAmount() Money   { return o.totalAmount }
func (o *Order) Status() OrderStatus  { return o.status }
func (o *Order) CreatedAt() time.Time { return o.createdAt }

func (o *Order) SetTitle(title string) { o.title = title }
func (o *Order) SetBuyerID(id string)  { o.buyerID = id }
func (o *Order) SetSellerID(id string) { o.sellerID = id }

// Validate checks the business invariants of the order.
func (o *Order) Validate() error {
	if o.buyerID == o.sellerID {
		return errors.New("buyer and seller must be different")
	}
	if len(o.items) == 0 {
		return errors.New("order must have at least one item")
	}
	for _, item := range o.items {
		if err := item.validate(); err != nil {
			return err
		}
	}
	return nil
}

// AddItem appends an OrderItem to the order and recalculates the total.
func (o *Order) AddItem(item *OrderItem) {
	item.orderID = o.orderID
	o.items = append(o.items, item)
	o.recalcTotal()
}

func (o *Order) recalcTotal() {
	total := Zero
	for _, item := range o.items {
		total = total.Add(item.price.Multiply(item.quantity))
	}
	o.totalAmount = total
}

// Confirm transitions CREATED → CONFIRMED.
func (o *Order) Confirm() error {
	if o.status != StatusCreated {
		return errors.New("order can only be confirmed from CREATED state")
	}
	o.status = StatusConfirmed
	o.updatedAt = time.Now()
	return nil
}

// Pay transitions CONFIRMED → PAID.
func (o *Order) Pay() error {
	if o.status != StatusConfirmed {
		return errors.New("order can only be paid from CONFIRMED state")
	}
	o.status = StatusPaid
	o.updatedAt = time.Now()
	return nil
}

// Ship transitions PAID → SHIPPED.
func (o *Order) Ship() error {
	if o.status != StatusPaid {
		return errors.New("order can only be shipped from PAID state")
	}
	o.status = StatusShipped
	o.updatedAt = time.Now()
	return nil
}

// Deliver transitions SHIPPED → DELIVERED.
func (o *Order) Deliver() error {
	if o.status != StatusShipped {
		return errors.New("order can only be delivered from SHIPPED state")
	}
	o.status = StatusDelivered
	o.updatedAt = time.Now()
	return nil
}

// Cancel transitions any non-delivered order to CANCELLED.
func (o *Order) Cancel() error {
	if o.status == StatusDelivered {
		return errors.New("delivered orders cannot be cancelled")
	}
	o.status = StatusCancelled
	o.updatedAt = time.Now()
	return nil
}

// ── OrderItem ─────────────────────────────────────────────────────────────────

// OrderItem is a child entity within the Order aggregate.
type OrderItem struct {
	itemID      OrderItemID
	orderID     OrderID
	productID   ProductID
	productName string
	price       Money
	quantity    int
}

func NewOrderItem(productID ProductID, productName string, price Money, quantity int) *OrderItem {
	return &OrderItem{
		itemID:      NewOrderItemID(),
		productID:   productID,
		productName: productName,
		price:       price,
		quantity:    quantity,
	}
}

func (item *OrderItem) validate() error {
	if item.productID.Value() == "" {
		return errors.New("productId is required")
	}
	if item.quantity < 1 || item.quantity > 100 {
		return errors.New("quantity must be between 1 and 100")
	}
	return nil
}

func (item *OrderItem) ProductID() ProductID { return item.productID }
func (item *OrderItem) ProductName() string  { return item.productName }
func (item *OrderItem) Price() Money         { return item.price }
func (item *OrderItem) Quantity() int        { return item.quantity }
