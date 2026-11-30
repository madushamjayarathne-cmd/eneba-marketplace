package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	defaultOrderPageSize = 20
	maxOrderPageSize     = 50
	// maxOrderPage keeps (page-1)*pageSize far from integer overflow.
	maxOrderPage = 100000
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// KeyDecrypter reverses digital key encryption at rest. platform.KeyCipher satisfies it.
type KeyDecrypter interface {
	Decrypt(ciphertext, nonce []byte) ([]byte, error)
}

// Order is a completed purchase. Items are snapshots taken at purchase time, so later catalog edits do not change history.
type Order struct {
	ID         string
	Status     string
	TotalCents int64
	Currency   string
	CreatedAt  time.Time
	Items      []OrderItem
}

type OrderItem struct {
	ID             string
	OfferID        string
	ProductName    string
	SellerName     string
	UnitPriceCents int64
	Quantity       int
	// ImageURL comes from the current product record and may be empty when the product has no image.
	ImageURL string
	// Keys is filled only by GetOrder for the owner. It is never set by checkout responses.
	Keys []string
}

type OrderSummary struct {
	ID         string
	Status     string
	TotalCents int64
	Currency   string
	ItemCount  int
	CreatedAt  time.Time
}

type OrderPage struct {
	Items    []OrderSummary
	Page     int
	PageSize int
	Total    int
}

type OrderListQuery struct {
	Page     *int
	PageSize *int
}

type OrderRepository interface {
	// ListOrders returns one page of the user's orders, newest first.
	ListOrders(ctx context.Context, userID string, page, pageSize int) ([]OrderSummary, int, error)
	// GetOrder returns ErrNotFound unless the order exists and belongs to userID.
	GetOrder(ctx context.Context, userID, orderID string) (Order, error)
}

type OrdersService struct {
	repo OrderRepository
}

func NewOrdersService(repo OrderRepository) *OrdersService {
	return &OrdersService{repo: repo}
}

func (s *OrdersService) ListOrders(ctx context.Context, userID string, q OrderListQuery) (OrderPage, error) {
	verr := newValidationError()
	page := 1
	if q.Page != nil {
		if *q.Page < 1 || *q.Page > maxOrderPage {
			verr.Fields["page"] = fmt.Sprintf("must be between 1 and %d", maxOrderPage)
		} else {
			page = *q.Page
		}
	}
	pageSize := defaultOrderPageSize
	if q.PageSize != nil {
		if *q.PageSize < 1 || *q.PageSize > maxOrderPageSize {
			verr.Fields["page_size"] = "must be between 1 and 50"
		} else {
			pageSize = *q.PageSize
		}
	}
	if len(verr.Fields) > 0 {
		return OrderPage{}, verr
	}

	items, total, err := s.repo.ListOrders(ctx, userID, page, pageSize)
	if err != nil {
		return OrderPage{}, err
	}
	return OrderPage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

// GetOrder treats a malformed ID the same as a missing one, so callers cannot probe the ID format.
func (s *OrdersService) GetOrder(ctx context.Context, userID, orderID string) (Order, error) {
	if !uuidPattern.MatchString(orderID) {
		return Order{}, ErrNotFound
	}
	return s.repo.GetOrder(ctx, userID, strings.ToLower(orderID))
}
