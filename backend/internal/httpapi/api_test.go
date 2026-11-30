package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/httpapi"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/store"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testutil.SeededDB(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	catalog := service.NewCatalogService(store.NewCatalogStore(db))
	homepage := service.NewHomepageService(store.NewHomepageStore(db))
	auth := service.NewAuthService(store.NewUserStore(db), platform.NewJWTIssuer(testJWTSecret, service.SessionTTL))
	checkout := service.NewCheckoutService(store.NewCheckoutStore(db), platform.SimulatedPayments{})
	orders := service.NewOrdersService(store.NewOrderStore(db, testutil.Cipher(t)))
	return httpapi.NewRouter(httpapi.Deps{
		Logger:   logger,
		SQLDB:    sqlDB,
		Catalog:  httpapi.NewCatalogHandler(catalog, logger),
		Homepage: httpapi.NewHomepageHandler(homepage, logger),
		Auth:     httpapi.NewAuthHandler(auth, logger, false),
		Checkout: httpapi.NewCheckoutHandler(checkout, logger),
		Orders:   httpapi.NewOrdersHandler(orders, logger),
	})
}

// testJWTSecret is only used by tests. It satisfies the 32-character minimum.
const testJWTSecret = "test-only-secret-with-at-least-32-chars"

func get(t *testing.T, r http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body
}

// postJSON sends a same-origin JSON request. Optional cookies and headers are added in order.
func postJSON(t *testing.T, r http.Handler, path string, body any, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// sessionCookie returns the eneba_session cookie from a response, or nil.
func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "eneba_session" {
			return c
		}
	}
	return nil
}

func TestHealthzReportsDatabaseUp(t *testing.T) {
	rec := get(t, newTestRouter(t), "/healthz")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"status":"ok","database":"up"}`, rec.Body.String())
}

func TestInvalidCatalogInputReturns400WithErrorEnvelope(t *testing.T) {
	r := newTestRouter(t)
	paths := []string{
		"/api/v1/products?sort=newest",
		"/api/v1/products?page_size=500",
		"/api/v1/products?min_price=500&max_price=100",
		"/api/v1/search?q=a",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			rec := get(t, r, path)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, decode(t, rec), "error")
		})
	}
}

func TestUnknownProductReturns404(t *testing.T) {
	r := newTestRouter(t)
	for _, path := range []string{
		"/api/v1/products/does-not-exist",
		"/api/v1/products/does-not-exist/offers",
	} {
		t.Run(path, func(t *testing.T) {
			rec := get(t, r, path)

			assert.Equal(t, http.StatusNotFound, rec.Code)
			errObj := decode(t, rec)["error"].(map[string]any)
			assert.Equal(t, "NOT_FOUND", errObj["code"])
		})
	}
}

func TestOffersReportStockWithoutExposingCounts(t *testing.T) {
	r := newTestRouter(t)

	soldOut := decode(t, get(t, r, "/api/v1/products/summit-breakers/offers"))["offers"].([]any)
	require.NotEmpty(t, soldOut)
	for _, o := range soldOut {
		offer := o.(map[string]any)
		assert.Equal(t, false, offer["in_stock"])
		assert.NotContains(t, offer, "available_keys")
	}

	inStock := decode(t, get(t, r, "/api/v1/products/eldoria-quest/offers"))["offers"].([]any)
	require.NotEmpty(t, inStock)
	anyInStock := false
	for _, o := range inStock {
		anyInStock = anyInStock || o.(map[string]any)["in_stock"] == true
	}
	assert.True(t, anyInStock)
}

func TestHomepageBlocksAreServedIndependently(t *testing.T) {
	r := newTestRouter(t)

	list := get(t, r, "/api/v1/home/blocks")
	require.Equal(t, http.StatusOK, list.Code)
	assert.Len(t, decode(t, list)["blocks"].([]any), 4)

	rec := get(t, r, "/api/v1/home/blocks/best_sellers")
	require.Equal(t, http.StatusOK, rec.Code)
	body := decode(t, rec)
	assert.Equal(t, "best_sellers", body["key"])
	assert.Equal(t, "product_row", body["type"])
	assert.NotEmpty(t, body["items"])
}

func TestUnknownHomepageBlockReturns404(t *testing.T) {
	rec := get(t, newTestRouter(t), "/api/v1/home/blocks/no_such_block")

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
