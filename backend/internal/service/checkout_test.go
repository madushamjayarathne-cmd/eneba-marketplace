package service

import (
	"context"
	"errors"
	"testing"
)

const (
	offerA = "11111111-1111-4111-8111-111111111111"
	offerB = "22222222-2222-4222-8222-222222222222"
	offerC = "33333333-3333-4333-8333-333333333333"
)

type fakePayments struct {
	declined bool
	err      error
	calls    int
	amount   int64
	currency string
}

func (p *fakePayments) Charge(_ context.Context, _ string, amountCents int64, currency string) (bool, error) {
	p.calls++
	p.amount, p.currency = amountCents, currency
	return p.declined, p.err
}

// fakeCheckoutRepo applies a transaction's writes only when fn succeeds, mirroring commit and rollback.
type fakeCheckoutRepo struct {
	offers   map[string]PricedOffer
	stock    map[string][]string
	orders   map[string]Order // keyed by userID+idempotency key
	commits  int
	rollback int
}

func newFakeCheckoutRepo() *fakeCheckoutRepo {
	return &fakeCheckoutRepo{
		offers: map[string]PricedOffer{
			offerA: {OfferID: offerA, ProductName: "Game A", SellerName: "Seller 1", PriceCents: 1999, Currency: "EUR"},
			offerB: {OfferID: offerB, ProductName: "Game B", SellerName: "Seller 2", PriceCents: 500, Currency: "EUR"},
			offerC: {OfferID: offerC, ProductName: "Game C", SellerName: "Seller 3", PriceCents: 900, Currency: "USD"},
		},
		stock: map[string][]string{
			offerA: {"key-a1", "key-a2", "key-a3", "key-a4", "key-a5", "key-a6", "key-a7", "key-a8", "key-a9", "key-a10"},
			offerB: {"key-b1"},
			offerC: {"key-c1"},
		},
		orders: map[string]Order{},
	}
}

func (r *fakeCheckoutRepo) WithCheckoutTx(_ context.Context, userID, key string, fn func(CheckoutTx) (Order, bool, error)) (Order, bool, error) {
	tx := &fakeTx{repo: r, stock: cloneStock(r.stock), orders: cloneOrders(r.orders)}
	order, created, err := fn(tx)
	if err != nil {
		r.rollback++
		return Order{}, false, err
	}
	r.commits++
	r.stock = tx.stock
	r.orders = tx.orders
	return order, created, nil
}

type fakeTx struct {
	repo   *fakeCheckoutRepo
	stock  map[string][]string
	orders map[string]Order
}

func (tx *fakeTx) FindOrderByKey(_ context.Context, userID, key string) (Order, bool, error) {
	o, ok := tx.orders[userID+"|"+key]
	return o, ok, nil
}

func (tx *fakeTx) PriceOffers(_ context.Context, ids []string) ([]PricedOffer, error) {
	var out []PricedOffer
	for _, id := range ids {
		if o, ok := tx.repo.offers[id]; ok {
			out = append(out, o)
		}
	}
	return out, nil
}

func (tx *fakeTx) ReserveKeys(_ context.Context, offerID string, quantity int) ([]string, error) {
	keys := tx.stock[offerID]
	n := min(quantity, len(keys))
	taken := keys[:n]
	tx.stock[offerID] = keys[n:]
	return taken, nil
}

func (tx *fakeTx) CreateOrder(_ context.Context, userID, key, currency string, total int64, lines []PricedLine) (Order, error) {
	o := Order{ID: "order-1", Status: "paid", TotalCents: total, Currency: currency}
	for _, l := range lines {
		o.Items = append(o.Items, OrderItem{OfferID: l.OfferID, ProductName: l.ProductName, UnitPriceCents: l.UnitPriceCents, Quantity: l.Quantity})
	}
	tx.orders[userID+"|"+key] = o
	return o, nil
}

func cloneStock(in map[string][]string) map[string][]string {
	out := make(map[string][]string, len(in))
	for k, v := range in {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func cloneOrders(in map[string]Order) map[string]Order {
	out := make(map[string]Order, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func validCommand() CheckoutCommand {
	return CheckoutCommand{
		UserID:         "user-1",
		IdempotencyKey: "key-123",
		Items:          []CheckoutLine{{OfferID: offerA, Quantity: 2}, {OfferID: offerB, Quantity: 1}},
		PaymentMethod:  "card",
		CardToken:      "tok_test_approved",
	}
}

func TestCheckoutValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CheckoutCommand)
		field  string
	}{
		{name: "valid command", mutate: func(*CheckoutCommand) {}},
		{name: "empty idempotency key", mutate: func(c *CheckoutCommand) { c.IdempotencyKey = "" }, field: "Idempotency-Key"},
		{name: "idempotency key with spaces", mutate: func(c *CheckoutCommand) { c.IdempotencyKey = "a b" }, field: "Idempotency-Key"},
		{name: "idempotency key at 128 characters", mutate: func(c *CheckoutCommand) {
			c.IdempotencyKey = repeat('k', 128)
		}},
		{name: "idempotency key at 129 characters", mutate: func(c *CheckoutCommand) { c.IdempotencyKey = repeat('k', 129) }, field: "Idempotency-Key"},
		{name: "no items", mutate: func(c *CheckoutCommand) { c.Items = nil }, field: "items"},
		{name: "21 items", mutate: func(c *CheckoutCommand) {
			c.Items = make([]CheckoutLine, 21)
			for i := range c.Items {
				c.Items[i] = CheckoutLine{OfferID: offerA, Quantity: 1}
			}
		}, field: "items"},
		{name: "non-uuid offer", mutate: func(c *CheckoutCommand) { c.Items[0].OfferID = "not-a-uuid" }, field: "items[0].offer_id"},
		{name: "repeated offer", mutate: func(c *CheckoutCommand) { c.Items[1].OfferID = offerA }, field: "items[1].offer_id"},
		{name: "quantity zero", mutate: func(c *CheckoutCommand) { c.Items[0].Quantity = 0 }, field: "items[0].quantity"},
		{name: "quantity eleven", mutate: func(c *CheckoutCommand) { c.Items[0].Quantity = 11 }, field: "items[0].quantity"},
		{name: "quantity ten is allowed", mutate: func(c *CheckoutCommand) { c.Items[0].Quantity = 10 }},
		{name: "unsupported payment method", mutate: func(c *CheckoutCommand) { c.PaymentMethod = "cash" }, field: "payment.method"},
		{name: "empty card token", mutate: func(c *CheckoutCommand) { c.CardToken = "" }, field: "payment.card_token"},
		{name: "card token with symbols", mutate: func(c *CheckoutCommand) { c.CardToken = "tok;drop" }, field: "payment.card_token"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeCheckoutRepo()
			pay := &fakePayments{}
			cmd := validCommand()
			tc.mutate(&cmd)

			_, err := NewCheckoutService(repo, pay).Checkout(context.Background(), cmd)
			if tc.field == "" {
				if err != nil {
					t.Fatalf("Checkout() error = %v, want nil", err)
				}
				return
			}
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("Checkout() error = %v, want *ValidationError", err)
			}
			if _, ok := verr.Fields[tc.field]; !ok {
				t.Errorf("fields = %v, want key %q", verr.Fields, tc.field)
			}
			if pay.calls != 0 {
				t.Error("invalid input must never reach the payment provider")
			}
		})
	}
}

func TestCheckoutTotalsAreServerPriced(t *testing.T) {
	repo := newFakeCheckoutRepo()
	pay := &fakePayments{}

	res, err := NewCheckoutService(repo, pay).Checkout(context.Background(), validCommand())
	if err != nil {
		t.Fatalf("Checkout() error = %v", err)
	}
	const want = int64(2*1999 + 500)
	if res.Order.TotalCents != want || pay.amount != want {
		t.Errorf("total = %d, charged = %d, want %d", res.Order.TotalCents, pay.amount, want)
	}
	if pay.currency != "EUR" || !res.Created {
		t.Errorf("currency = %q, created = %v", pay.currency, res.Created)
	}
}

func TestCheckoutRejectsMixedCurrencies(t *testing.T) {
	repo := newFakeCheckoutRepo()
	pay := &fakePayments{}
	cmd := validCommand()
	cmd.Items = []CheckoutLine{{OfferID: offerA, Quantity: 1}, {OfferID: offerC, Quantity: 1}}

	_, err := NewCheckoutService(repo, pay).Checkout(context.Background(), cmd)
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error = %v, want validation error", err)
	}
	if _, ok := verr.Fields["items[1].offer_id"]; !ok {
		t.Errorf("fields = %v, want currency error on items[1]", verr.Fields)
	}
	if pay.calls != 0 || repo.commits != 0 {
		t.Error("mixed-currency checkout must not charge or commit")
	}
}

func TestCheckoutMissingOfferIsRejected(t *testing.T) {
	repo := newFakeCheckoutRepo()
	cmd := validCommand()
	cmd.Items = []CheckoutLine{{OfferID: "99999999-9999-4999-8999-999999999999", Quantity: 1}}

	_, err := NewCheckoutService(repo, &fakePayments{}).Checkout(context.Background(), cmd)
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Fields["items[0].offer_id"] == "" {
		t.Fatalf("error = %v, want offer-not-found on items[0]", err)
	}
}

func TestCheckoutInsufficientStockRollsBackEverything(t *testing.T) {
	repo := newFakeCheckoutRepo()
	pay := &fakePayments{}
	cmd := validCommand()
	cmd.Items = []CheckoutLine{{OfferID: offerA, Quantity: 2}, {OfferID: offerB, Quantity: 2}} // only one key for B

	_, err := NewCheckoutService(repo, pay).Checkout(context.Background(), cmd)
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("error = %v, want ErrInsufficientStock", err)
	}
	if pay.calls != 0 {
		t.Error("payment must not be charged when stock is short")
	}
	if len(repo.stock[offerA]) != 10 || repo.rollback != 1 || len(repo.orders) != 0 {
		t.Errorf("rollback incomplete: stock A=%v rollbacks=%d orders=%d", repo.stock[offerA], repo.rollback, len(repo.orders))
	}
}

func TestCheckoutPaymentDeclinedRollsBackKeys(t *testing.T) {
	tests := []struct {
		name    string
		pay     *fakePayments
		wantErr error
	}{
		{name: "declined", pay: &fakePayments{declined: true}, wantErr: ErrPaymentDeclined},
		{name: "provider failure", pay: &fakePayments{err: errors.New("gateway down")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeCheckoutRepo()
			_, err := NewCheckoutService(repo, tc.pay).Checkout(context.Background(), validCommand())
			if err == nil {
				t.Fatal("Checkout() error = nil, want failure")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, want %v", err, tc.wantErr)
			}
			if len(repo.stock[offerA]) != 10 || len(repo.stock[offerB]) != 1 {
				t.Errorf("keys were not released: A=%v B=%v", repo.stock[offerA], repo.stock[offerB])
			}
			if len(repo.orders) != 0 {
				t.Error("no order may persist after a failed payment")
			}
		})
	}
}

func TestCheckoutSuccessAllocatesDistinctKeys(t *testing.T) {
	repo := newFakeCheckoutRepo()
	res, err := NewCheckoutService(repo, &fakePayments{}).Checkout(context.Background(), validCommand())
	if err != nil {
		t.Fatalf("Checkout() error = %v", err)
	}
	if res.Order.ID == "" || repo.commits != 1 {
		t.Fatalf("order = %+v commits = %d", res.Order, repo.commits)
	}
	if len(repo.stock[offerA]) != 8 || len(repo.stock[offerB]) != 0 {
		t.Errorf("remaining stock A=%v B=%v", repo.stock[offerA], repo.stock[offerB])
	}
}

func TestCheckoutIdempotency(t *testing.T) {
	repo := newFakeCheckoutRepo()
	pay := &fakePayments{}
	svc := NewCheckoutService(repo, pay)

	first, err := svc.Checkout(context.Background(), validCommand())
	if err != nil {
		t.Fatalf("first Checkout() error = %v", err)
	}

	t.Run("same key and same lines returns the existing order without charging again", func(t *testing.T) {
		again, err := svc.Checkout(context.Background(), validCommand())
		if err != nil {
			t.Fatalf("replay error = %v", err)
		}
		if again.Created || again.Order.ID != first.Order.ID {
			t.Errorf("replay = %+v, want existing order", again)
		}
		if pay.calls != 1 {
			t.Errorf("payment calls = %d, want 1", pay.calls)
		}
	})

	t.Run("same key with different lines conflicts", func(t *testing.T) {
		cmd := validCommand()
		cmd.Items = []CheckoutLine{{OfferID: offerA, Quantity: 1}}
		_, err := svc.Checkout(context.Background(), cmd)
		if !errors.Is(err, ErrIdempotencyConflict) {
			t.Errorf("error = %v, want ErrIdempotencyConflict", err)
		}
	})

	t.Run("same key for another user is a new purchase", func(t *testing.T) {
		cmd := validCommand()
		cmd.UserID = "user-2"
		cmd.Items = []CheckoutLine{{OfferID: offerC, Quantity: 1}}
		res, err := svc.Checkout(context.Background(), cmd)
		if err != nil || !res.Created {
			t.Errorf("Checkout() = (%+v, %v), want a created order", res, err)
		}
	})
}

func repeat(c byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}
