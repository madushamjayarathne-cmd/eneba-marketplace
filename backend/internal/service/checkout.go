package service

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	maxCheckoutLines  = 20
	minLineQuantity   = 1
	maxLineQuantity   = 10
	paymentMethodCard = "card"
)

var (
	idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	cardTokenPattern      = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
)

// CheckoutLine carries only what the client may choose. Prices are never accepted from the client.
type CheckoutLine struct {
	OfferID  string
	Quantity int
}

type CheckoutCommand struct {
	UserID         string
	IdempotencyKey string
	Items          []CheckoutLine
	PaymentMethod  string
	CardToken      string
}

type CheckoutResult struct {
	Order Order
	// Created is false when an existing order was returned for a repeated idempotency key.
	Created bool
}

// PaymentProvider reports a decline as declined=true with a nil error. A non-nil error means the provider itself failed.
type PaymentProvider interface {
	Charge(ctx context.Context, cardToken string, amountCents int64, currency string) (declined bool, err error)
}

// PricedOffer is an active offer with its current price, read inside the checkout transaction.
type PricedOffer struct {
	OfferID     string
	ProductName string
	SellerName  string
	PriceCents  int64
	Currency    string
}

// PricedLine is one order line with its reserved digital key IDs.
type PricedLine struct {
	OfferID        string
	ProductName    string
	SellerName     string
	UnitPriceCents int64
	Quantity       int
	KeyIDs         []string
}

// CheckoutTx is the set of data operations that run inside one database transaction.
type CheckoutTx interface {
	// FindOrderByKey returns the order created under this user's idempotency key, if any.
	FindOrderByKey(ctx context.Context, userID, key string) (Order, bool, error)
	// PriceOffers returns only offers that exist and are active. Missing IDs are simply absent from the result.
	PriceOffers(ctx context.Context, offerIDs []string) ([]PricedOffer, error)
	// ReserveKeys locks up to quantity available keys for the offer and returns their IDs. It may return fewer.
	ReserveKeys(ctx context.Context, offerID string, quantity int) ([]string, error)
	// CreateOrder inserts the order and its lines, and marks the reserved keys as sold.
	CreateOrder(ctx context.Context, userID, key, currency string, totalCents int64, lines []PricedLine) (Order, error)
}

// CheckoutRepository runs fn inside one transaction. The transaction is serialised per user and key, and rolls back if fn returns an error.
type CheckoutRepository interface {
	WithCheckoutTx(ctx context.Context, userID, key string, fn func(tx CheckoutTx) (Order, bool, error)) (Order, bool, error)
}

type CheckoutService struct {
	repo     CheckoutRepository
	payments PaymentProvider
}

func NewCheckoutService(repo CheckoutRepository, payments PaymentProvider) *CheckoutService {
	return &CheckoutService{repo: repo, payments: payments}
}

func (s *CheckoutService) Checkout(ctx context.Context, cmd CheckoutCommand) (CheckoutResult, error) {
	if err := validateCheckout(cmd); err != nil {
		return CheckoutResult{}, err
	}
	items := make([]CheckoutLine, len(cmd.Items))
	for i, item := range cmd.Items {
		items[i] = CheckoutLine{OfferID: strings.ToLower(item.OfferID), Quantity: item.Quantity}
	}

	order, created, err := s.repo.WithCheckoutTx(ctx, cmd.UserID, cmd.IdempotencyKey, func(tx CheckoutTx) (Order, bool, error) {
		return s.purchase(ctx, tx, cmd, items)
	})
	if err != nil {
		return CheckoutResult{}, err
	}
	return CheckoutResult{Order: order, Created: created}, nil
}

// purchase runs inside the transaction. Any error it returns causes a full rollback, so no order, key sale, or charge persists.
func (s *CheckoutService) purchase(ctx context.Context, tx CheckoutTx, cmd CheckoutCommand, items []CheckoutLine) (Order, bool, error) {
	existing, found, err := tx.FindOrderByKey(ctx, cmd.UserID, cmd.IdempotencyKey)
	if err != nil {
		return Order{}, false, err
	}
	if found {
		if sameLines(existing, items) {
			return existing, false, nil
		}
		return Order{}, false, ErrIdempotencyConflict
	}

	offerIDs := make([]string, 0, len(items))
	for _, item := range items {
		offerIDs = append(offerIDs, item.OfferID)
	}
	priced, err := tx.PriceOffers(ctx, offerIDs)
	if err != nil {
		return Order{}, false, err
	}
	byID := make(map[string]PricedOffer, len(priced))
	for _, p := range priced {
		byID[p.OfferID] = p
	}

	verr := newValidationError()
	currency := ""
	var total int64
	lines := make([]PricedLine, 0, len(items))
	for i, item := range items {
		field := fmt.Sprintf("items[%d].offer_id", i)
		offer, ok := byID[item.OfferID]
		if !ok {
			verr.Fields[field] = "offer not found or not available"
			continue
		}
		if currency == "" {
			currency = offer.Currency
		} else if offer.Currency != currency {
			verr.Fields[field] = "all offers in one checkout must use the same currency"
			continue
		}
		total += offer.PriceCents * int64(item.Quantity)
		lines = append(lines, PricedLine{
			OfferID:        offer.OfferID,
			ProductName:    offer.ProductName,
			SellerName:     offer.SellerName,
			UnitPriceCents: offer.PriceCents,
			Quantity:       item.Quantity,
		})
	}
	if len(verr.Fields) > 0 {
		return Order{}, false, verr
	}

	// Reserve in offer-ID order so concurrent checkouts lock keys in the same sequence.
	sort.Slice(lines, func(i, j int) bool { return lines[i].OfferID < lines[j].OfferID })
	for i := range lines {
		keyIDs, err := tx.ReserveKeys(ctx, lines[i].OfferID, lines[i].Quantity)
		if err != nil {
			return Order{}, false, err
		}
		if len(keyIDs) < lines[i].Quantity {
			return Order{}, false, ErrInsufficientStock
		}
		lines[i].KeyIDs = keyIDs
	}

	declined, err := s.payments.Charge(ctx, cmd.CardToken, total, currency)
	if err != nil {
		return Order{}, false, fmt.Errorf("charge payment: %w", err)
	}
	if declined {
		return Order{}, false, ErrPaymentDeclined
	}

	order, err := tx.CreateOrder(ctx, cmd.UserID, cmd.IdempotencyKey, currency, total, lines)
	if err != nil {
		return Order{}, false, err
	}
	return order, true, nil
}

// sameLines reports whether a stored order holds exactly the requested offers and quantities.
func sameLines(order Order, items []CheckoutLine) bool {
	if len(order.Items) != len(items) {
		return false
	}
	want := make(map[string]int, len(items))
	for _, item := range items {
		want[item.OfferID] = item.Quantity
	}
	for _, item := range order.Items {
		if q, ok := want[strings.ToLower(item.OfferID)]; !ok || q != item.Quantity {
			return false
		}
	}
	return true
}

func validateCheckout(cmd CheckoutCommand) error {
	verr := newValidationError()
	if !idempotencyKeyPattern.MatchString(cmd.IdempotencyKey) {
		verr.Fields["Idempotency-Key"] = "must be 1-128 characters: letters, digits, '.', '_', ':' or '-'"
	}

	switch {
	case len(cmd.Items) < 1 || len(cmd.Items) > maxCheckoutLines:
		verr.Fields["items"] = fmt.Sprintf("must contain between 1 and %d offers", maxCheckoutLines)
	default:
		seen := make(map[string]bool, len(cmd.Items))
		for i, item := range cmd.Items {
			field := fmt.Sprintf("items[%d]", i)
			id := strings.ToLower(item.OfferID)
			switch {
			case !uuidPattern.MatchString(item.OfferID):
				verr.Fields[field+".offer_id"] = "must be a UUID"
			case seen[id]:
				verr.Fields[field+".offer_id"] = "must not repeat an offer"
			default:
				seen[id] = true
			}
			if item.Quantity < minLineQuantity || item.Quantity > maxLineQuantity {
				verr.Fields[field+".quantity"] = fmt.Sprintf("must be between %d and %d", minLineQuantity, maxLineQuantity)
			}
		}
	}

	if cmd.PaymentMethod != paymentMethodCard {
		verr.Fields["payment.method"] = `must be "card"`
	}
	if !cardTokenPattern.MatchString(cmd.CardToken) {
		verr.Fields["payment.card_token"] = "must be 1-64 letters, digits or underscores"
	}

	if len(verr.Fields) > 0 {
		return verr
	}
	return nil
}
