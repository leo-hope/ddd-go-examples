package order

// DomainService handles order operations that don't belong on the aggregate root.
type DomainService struct{}

func NewDomainService() *DomainService { return &DomainService{} }

// NextID generates a new UUID for an order.
func (s *DomainService) NextID() string { return newUUID() }
