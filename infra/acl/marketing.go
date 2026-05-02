package acl

import (
	"log/slog"

	domainacl "github.com/leo-hope/ddd-go-examples/domain/acl"
)

// MarketingServiceImpl calls the external marketing/UMP bounded context.
type MarketingServiceImpl struct{}

func NewMarketingService() *MarketingServiceImpl { return &MarketingServiceImpl{} }

func (s *MarketingServiceImpl) CalcPrice(req domainacl.CalcPriceRequest) (*domainacl.CalcPriceResponse, error) {
	// TODO: call marketing service for discount calculation.
	slog.Info("calcPrice", "buyerId", req.BuyerID, "items", len(req.Items))
	return nil, nil // nil means "no discount, use original price"
}
