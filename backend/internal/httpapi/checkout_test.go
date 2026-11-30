package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// checkoutRequest posts to /checkout with an optional session cookie and Idempotency-Key.
func checkoutRequest(t *testing.T, r http.Handler, cookie *http.Cookie, key string, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// cardCheckout builds a checkout body for one offer and a card token.
func cardCheckout(offerID string, quantity int, token string) map[string]any {
	return map[string]any{
		"items":   []map[string]any{{"offer_id": offerID, "quantity": quantity}},
		"payment": map[string]any{"method": "card", "card_token": token},
	}
}

// uniqueKey returns an Idempotency-Key that no other test request uses.
func uniqueKey() string {
	return "test-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func orderIDOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decode(t, rec)["order"].(map[string]any)["id"].(string)
}

func TestCheckoutRequiresAuthentication(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	offerID := f.AddOffer(1000, 2)

	rec := checkoutRequest(t, r, nil, uniqueKey(), cardCheckout(offerID, 1, platform.TestCardApproved))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, int64(2), f.CountKeys(offerID, "available"))
}

func TestCheckoutSuccessCreatesOrderWithoutExposingKeys(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	buyer := f.AddUser()
	cookie := loginAs(t, r, buyer)
	offerID := f.AddOffer(1500, 3)

	rec := checkoutRequest(t, r, cookie, uniqueKey(), cardCheckout(offerID, 2, platform.TestCardApproved))

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	assert.NotContains(t, rec.Body.String(), testutil.KeyPrefix, "checkout response must not contain key codes")
	order := decode(t, rec)["order"].(map[string]any)
	assert.Equal(t, "fulfilled", order["status"])
	assert.Equal(t, float64(3000), order["total_cents"])
	assert.Equal(t, int64(1), f.CountKeys(offerID, "available"))
	assert.Equal(t, int64(2), f.CountKeys(offerID, "sold"))
	assert.Equal(t, int64(1), f.CountOrders(buyer.ID))

	detail := authedGet(t, r, "/api/v1/orders/"+orderIDOf(t, rec), cookie)
	require.Equal(t, http.StatusOK, detail.Code, detail.Body.String())
	keys := decode(t, detail)["order"].(map[string]any)["items"].([]any)[0].(map[string]any)["keys"].([]any)
	assert.Len(t, keys, 2)
	for _, k := range keys {
		assert.True(t, strings.HasPrefix(k.(string), testutil.KeyPrefix))
	}
}

func TestCheckoutReplayReturnsSameOrderWithoutSecondCharge(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	buyer := f.AddUser()
	cookie := loginAs(t, r, buyer)
	offerID := f.AddOffer(1000, 3)
	key := uniqueKey()

	first := checkoutRequest(t, r, cookie, key, cardCheckout(offerID, 1, platform.TestCardApproved))
	require.Equal(t, http.StatusCreated, first.Code, first.Body.String())
	replay := checkoutRequest(t, r, cookie, key, cardCheckout(offerID, 1, platform.TestCardApproved))

	assert.Equal(t, http.StatusOK, replay.Code, replay.Body.String())
	assert.Equal(t, orderIDOf(t, first), orderIDOf(t, replay))
	assert.Equal(t, int64(1), f.CountKeys(offerID, "sold"))
	assert.Equal(t, int64(1), f.CountOrders(buyer.ID))
}

func TestCheckoutReusedKeyWithDifferentBodyConflicts(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	buyer := f.AddUser()
	cookie := loginAs(t, r, buyer)
	offerID := f.AddOffer(1000, 3)
	key := uniqueKey()

	require.Equal(t, http.StatusCreated, checkoutRequest(t, r, cookie, key, cardCheckout(offerID, 1, platform.TestCardApproved)).Code)
	conflict := checkoutRequest(t, r, cookie, key, cardCheckout(offerID, 2, platform.TestCardApproved))

	assert.Equal(t, http.StatusConflict, conflict.Code)
	assert.Equal(t, "IDEMPOTENCY_CONFLICT", errorCode(t, conflict))
	assert.Equal(t, int64(1), f.CountKeys(offerID, "sold"))
}

func TestCheckoutRejectsClientSuppliedPrices(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	cookie := loginAs(t, r, f.AddUser())
	offerID := f.AddOffer(1000, 1)
	body := cardCheckout(offerID, 1, platform.TestCardApproved)
	body["items"].([]map[string]any)[0]["unit_price_cents"] = 1

	rec := checkoutRequest(t, r, cookie, uniqueKey(), body)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, int64(1), f.CountKeys(offerID, "available"))
}

func TestCheckoutDeclinedPaymentPersistsNothing(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	buyer := f.AddUser()
	cookie := loginAs(t, r, buyer)
	offerID := f.AddOffer(1000, 2)

	rec := checkoutRequest(t, r, cookie, uniqueKey(), cardCheckout(offerID, 1, "tok_test_declined"))

	assert.Equal(t, http.StatusPaymentRequired, rec.Code)
	assert.Equal(t, "PAYMENT_DECLINED", errorCode(t, rec))
	assert.Equal(t, int64(2), f.CountKeys(offerID, "available"))
	assert.Equal(t, int64(0), f.CountKeys(offerID, "sold"))
	assert.Equal(t, int64(0), f.CountOrders(buyer.ID))
}

func TestCheckoutInsufficientStockPersistsNothing(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	buyer := f.AddUser()
	cookie := loginAs(t, r, buyer)
	offerID := f.AddOffer(1000, 1)

	rec := checkoutRequest(t, r, cookie, uniqueKey(), cardCheckout(offerID, 2, platform.TestCardApproved))

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Equal(t, "INSUFFICIENT_STOCK", errorCode(t, rec))
	assert.Equal(t, int64(1), f.CountKeys(offerID, "available"))
	assert.Equal(t, int64(0), f.CountOrders(buyer.ID))
}

func TestCheckoutValidatesInput(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	cookie := loginAs(t, r, f.AddUser())
	offerID := f.AddOffer(1000, 2)

	cases := map[string]struct {
		key  string
		body map[string]any
	}{
		"missing idempotency key": {"", cardCheckout(offerID, 1, platform.TestCardApproved)},
		"zero quantity":           {uniqueKey(), cardCheckout(offerID, 0, platform.TestCardApproved)},
		"quantity above limit":    {uniqueKey(), cardCheckout(offerID, 11, platform.TestCardApproved)},
		"malformed offer id":      {uniqueKey(), cardCheckout("not-a-uuid", 1, platform.TestCardApproved)},
		"empty items":             {uniqueKey(), map[string]any{"items": []any{}, "payment": map[string]any{"method": "card", "card_token": platform.TestCardApproved}}},
		"unsupported method":      {uniqueKey(), map[string]any{"items": []map[string]any{{"offer_id": offerID, "quantity": 1}}, "payment": map[string]any{"method": "cash", "card_token": platform.TestCardApproved}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := checkoutRequest(t, r, cookie, tc.key, tc.body)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.Equal(t, "VALIDATION_ERROR", errorCode(t, rec))
		})
	}
	assert.Equal(t, int64(2), f.CountKeys(offerID, "available"))
}

func TestOrdersAreVisibleOnlyToTheirOwner(t *testing.T) {
	f := testutil.NewFixture(t)
	r := newTestRouter(t)
	owner := loginAs(t, r, f.AddUser())
	intruder := loginAs(t, r, f.AddUser())
	offerID := f.AddOffer(1000, 1)

	created := checkoutRequest(t, r, owner, uniqueKey(), cardCheckout(offerID, 1, platform.TestCardApproved))
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	orderPath := "/api/v1/orders/" + orderIDOf(t, created)

	ownerView := authedGet(t, r, orderPath, owner)
	assert.Equal(t, http.StatusOK, ownerView.Code)

	crossUser := authedGet(t, r, orderPath, intruder)
	assert.Equal(t, http.StatusNotFound, crossUser.Code)
	assert.NotContains(t, crossUser.Body.String(), testutil.KeyPrefix)

	intruderList := decode(t, authedGet(t, r, "/api/v1/orders", intruder))
	assert.Equal(t, float64(0), intruderList["total"])

	ownerList := decode(t, authedGet(t, r, "/api/v1/orders", owner))
	assert.Equal(t, float64(1), ownerList["total"])

	anonymous := authedGet(t, r, orderPath, nil)
	assert.Equal(t, http.StatusUnauthorized, anonymous.Code)
}
