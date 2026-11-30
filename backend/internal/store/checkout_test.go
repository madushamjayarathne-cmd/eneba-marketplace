package store_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/store"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// checkoutOutcome captures one concurrent checkout attempt.
type checkoutOutcome struct {
	result service.CheckoutResult
	err    error
}

func runConcurrently(n int, fn func(i int) checkoutOutcome) []checkoutOutcome {
	out := make([]checkoutOutcome, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			out[i] = fn(i)
		}(i)
	}
	close(start)
	wg.Wait()
	return out
}

func TestConcurrentBuyersNeverOversellKeys(t *testing.T) {
	f := testutil.NewFixture(t)
	db := testutil.SeededDB(t)
	checkout := service.NewCheckoutService(store.NewCheckoutStore(db), platform.SimulatedPayments{})
	const keys, buyers = 3, 8
	offerID := f.AddOffer(1000, keys)

	users := make([]string, buyers)
	for i := range users {
		users[i] = f.AddUser().ID
	}

	outcomes := runConcurrently(buyers, func(i int) checkoutOutcome {
		res, err := checkout.Checkout(context.Background(), service.CheckoutCommand{
			UserID:         users[i],
			IdempotencyKey: "concurrent-buyer-" + users[i],
			Items:          []service.CheckoutLine{{OfferID: offerID, Quantity: 1}},
			PaymentMethod:  "card",
			CardToken:      platform.TestCardApproved,
		})
		return checkoutOutcome{res, err}
	})

	succeeded, soldOut := 0, 0
	for _, o := range outcomes {
		switch {
		case o.err == nil:
			succeeded++
		case errors.Is(o.err, service.ErrInsufficientStock):
			soldOut++
		default:
			t.Errorf("unexpected error: %v", o.err)
		}
	}
	assert.Equal(t, keys, succeeded, "exactly the available keys should be sold")
	assert.Equal(t, buyers-keys, soldOut)
	assert.Equal(t, int64(keys), f.CountKeys(offerID, "sold"))
	assert.Equal(t, int64(0), f.CountKeys(offerID, "available"))
	assert.Equal(t, int64(0), f.CountKeys(offerID, "reserved"), "no key may remain reserved after commit")
}

func TestConcurrentReplaysCreateOneOrder(t *testing.T) {
	f := testutil.NewFixture(t)
	db := testutil.SeededDB(t)
	checkout := service.NewCheckoutService(store.NewCheckoutStore(db), platform.SimulatedPayments{})
	offerID := f.AddOffer(1000, 2)
	buyer := f.AddUser()
	const attempts = 6

	outcomes := runConcurrently(attempts, func(int) checkoutOutcome {
		res, err := checkout.Checkout(context.Background(), service.CheckoutCommand{
			UserID:         buyer.ID,
			IdempotencyKey: "same-key-for-all",
			Items:          []service.CheckoutLine{{OfferID: offerID, Quantity: 1}},
			PaymentMethod:  "card",
			CardToken:      platform.TestCardApproved,
		})
		return checkoutOutcome{res, err}
	})

	orderIDs := map[string]bool{}
	created := 0
	for _, o := range outcomes {
		require.NoError(t, o.err)
		orderIDs[o.result.Order.ID] = true
		if o.result.Created {
			created++
		}
	}
	assert.Len(t, orderIDs, 1, "every attempt must resolve to the same order")
	assert.Equal(t, 1, created, "exactly one attempt may create the order")
	assert.Equal(t, int64(1), f.CountKeys(offerID, "sold"), "a single key must be allocated once")
	assert.Equal(t, int64(1), f.CountOrders(buyer.ID))
}
