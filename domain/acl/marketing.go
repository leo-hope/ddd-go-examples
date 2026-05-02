package acl

// CalcPriceRequest carries order context for pricing calculation.
type CalcPriceRequest struct {
	BuyerID  string
	SellerID string
	Items    []OrderItemInfo
}

// OrderItemInfo describes one line in the pricing request.
type OrderItemInfo struct {
	SkuID    string
	Quantity int
	Price    float64
}

// CalcPriceResponse contains the calculated price breakdown.
type CalcPriceResponse struct {
	TotalAmount    float64
	DiscountAmount float64
	FinalAmount    float64
}

// MarketingService is the ACL gateway to the marketing/UMP bounded context.
type MarketingService interface {
	CalcPrice(req CalcPriceRequest) (*CalcPriceResponse, error)
}
