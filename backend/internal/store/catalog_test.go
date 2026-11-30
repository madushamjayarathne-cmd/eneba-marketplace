package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/store"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCatalogService(t *testing.T) *service.CatalogService {
	t.Helper()
	db := testutil.SeededDB(t)
	return service.NewCatalogService(store.NewCatalogStore(db))
}

func slugs(hits []service.SearchHit) []string {
	out := make([]string, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.Slug)
	}
	return out
}

func TestSearchToleratesTyposAndPartialInput(t *testing.T) {
	svc := newCatalogService(t)
	ctx := context.Background()

	cases := []struct {
		name  string
		query string
		want  string
	}{
		{name: "missing letter", query: "Eldria Quest", want: "eldoria-quest"},
		{name: "dropped letter in product name", query: "starfrge odyssey", want: "starforge-odyssey"},
		{name: "partial word", query: "ember tid", want: "ember-tides"},
		{name: "case insensitive", query: "NEON DRIFT", want: "neon-drift-zero"},
		{name: "word order swapped", query: "quest eldoria", want: "eldoria-quest"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hits, err := svc.Search(ctx, tc.query, nil)
			require.NoError(t, err)
			assert.Contains(t, slugs(hits), tc.want)
		})
	}
}

func TestSearchReturnsNothingForUnrelatedQuery(t *testing.T) {
	svc := newCatalogService(t)

	hits, err := svc.Search(context.Background(), "zzqxvjk", nil)
	require.NoError(t, err)
	assert.Empty(t, hits)
}

func TestSearchHonoursLimit(t *testing.T) {
	svc := newCatalogService(t)
	limit := 2

	hits, err := svc.Search(context.Background(), "gift card", &limit)
	require.NoError(t, err)
	assert.Len(t, hits, limit)
}

func TestListProductsFiltersByPlatformRegionKindAndPrice(t *testing.T) {
	svc := newCatalogService(t)
	ctx := context.Background()

	t.Run("platform", func(t *testing.T) {
		page := mustList(t, svc, service.ProductFilter{Platform: strPtr("ps5")})
		require.NotEmpty(t, page.Items)
		for _, p := range page.Items {
			require.NotNil(t, p.Platform, p.Slug)
			assert.Equal(t, "ps5", p.Platform.Code, p.Slug)
		}
	})

	t.Run("region", func(t *testing.T) {
		page := mustList(t, svc, service.ProductFilter{Region: strPtr("eu")})
		require.NotEmpty(t, page.Items)
		for _, p := range page.Items {
			require.NotNil(t, p.Region, p.Slug)
			assert.Equal(t, "eu", p.Region.Code, p.Slug)
		}
	})

	t.Run("kind", func(t *testing.T) {
		page := mustList(t, svc, service.ProductFilter{Kind: strPtr("gift_card")})
		assert.Equal(t, int64(4), page.Total)
		for _, p := range page.Items {
			assert.Equal(t, "gift_card", p.Kind, p.Slug)
		}
	})

	t.Run("price range uses lowest offer", func(t *testing.T) {
		minPrice, maxPrice := int64(1000), int64(2000)
		page := mustList(t, svc, service.ProductFilter{MinPriceCents: &minPrice, MaxPriceCents: &maxPrice})
		require.NotEmpty(t, page.Items)
		for _, p := range page.Items {
			assert.GreaterOrEqual(t, p.MinPriceCents, minPrice, p.Slug)
			assert.LessOrEqual(t, p.MinPriceCents, maxPrice, p.Slug)
		}
	})

	t.Run("rejects inverted price range", func(t *testing.T) {
		minPrice, maxPrice := int64(5000), int64(100)
		_, err := svc.ListProducts(ctx, service.ProductFilter{MinPriceCents: &minPrice, MaxPriceCents: &maxPrice})
		assert.ErrorIs(t, err, service.ErrInvalidInput)
	})
}

func TestListProductsSortsByRequestedOrder(t *testing.T) {
	svc := newCatalogService(t)

	t.Run("price ascending", func(t *testing.T) {
		items := mustList(t, svc, service.ProductFilter{Sort: strPtr("price_asc"), PageSize: intPtr(60)}).Items
		require.NotEmpty(t, items)
		for i := 1; i < len(items); i++ {
			assert.LessOrEqual(t, items[i-1].MinPriceCents, items[i].MinPriceCents)
		}
	})

	t.Run("price descending", func(t *testing.T) {
		items := mustList(t, svc, service.ProductFilter{Sort: strPtr("price_desc"), PageSize: intPtr(60)}).Items
		require.NotEmpty(t, items)
		for i := 1; i < len(items); i++ {
			assert.GreaterOrEqual(t, items[i-1].MinPriceCents, items[i].MinPriceCents)
		}
	})

	t.Run("popularity descending by default", func(t *testing.T) {
		items := mustList(t, svc, service.ProductFilter{PageSize: intPtr(60)}).Items
		require.NotEmpty(t, items)
		for i := 1; i < len(items); i++ {
			assert.GreaterOrEqual(t, items[i-1].PopularityScore, items[i].PopularityScore)
		}
	})

	t.Run("name ascending", func(t *testing.T) {
		items := mustList(t, svc, service.ProductFilter{Sort: strPtr("name_asc"), PageSize: intPtr(60)}).Items
		require.NotEmpty(t, items)
		for i := 1; i < len(items); i++ {
			assert.LessOrEqual(t, strings.ToLower(items[i-1].Name), strings.ToLower(items[i].Name))
		}
	})
}

func TestListProductsPaginatesWithoutOverlap(t *testing.T) {
	svc := newCatalogService(t)

	first := mustList(t, svc, service.ProductFilter{Page: intPtr(1), PageSize: intPtr(5)})
	second := mustList(t, svc, service.ProductFilter{Page: intPtr(2), PageSize: intPtr(5)})

	require.Len(t, first.Items, 5)
	require.Len(t, second.Items, 5)
	assert.Equal(t, first.Total, second.Total)
	assert.Greater(t, first.Total, int64(10))

	seen := map[string]bool{}
	for _, p := range first.Items {
		seen[p.Slug] = true
	}
	for _, p := range second.Items {
		assert.False(t, seen[p.Slug], "page 2 repeated %s", p.Slug)
	}
}

func mustList(t *testing.T, svc *service.CatalogService, f service.ProductFilter) service.ProductPage {
	t.Helper()
	page, err := svc.ListProducts(context.Background(), f)
	require.NoError(t, err)
	return page
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
