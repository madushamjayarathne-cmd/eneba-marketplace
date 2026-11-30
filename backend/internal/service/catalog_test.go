package service

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// recordingCatalog embeds the interface so unused methods panic if a test reaches them unexpectedly.
type recordingCatalog struct {
	CatalogRepository
	lastQuery    ProductQuery
	lastSearch   string
	lastLimit    int
	lastDesc     bool
	listCalled   bool
	searchCalled bool
}

func (r *recordingCatalog) ListProducts(_ context.Context, q ProductQuery) ([]ProductSummary, int64, error) {
	r.listCalled = true
	r.lastQuery = q
	return nil, 0, nil
}

func (r *recordingCatalog) SearchProducts(_ context.Context, query string, limit int) ([]SearchHit, error) {
	r.searchCalled = true
	r.lastSearch, r.lastLimit = query, limit
	return nil, nil
}

func (r *recordingCatalog) GetProductBySlug(_ context.Context, slug string) (ProductDetail, error) {
	return ProductDetail{ProductSummary: ProductSummary{ID: "p-1", Slug: slug}}, nil
}

func (r *recordingCatalog) ListOffers(_ context.Context, _ string, descending bool) ([]Offer, error) {
	r.lastDesc = descending
	return nil, nil
}

func ptr[T any](v T) *T { return &v }

func assertInvalidFields(t *testing.T, err error, fields ...string) {
	t.Helper()
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error = %v, want *ValidationError", err)
	}
	for _, f := range fields {
		if _, ok := verr.Fields[f]; !ok {
			t.Errorf("fields = %v, missing %q", verr.Fields, f)
		}
	}
	if len(verr.Fields) != len(fields) {
		t.Errorf("fields = %v, want exactly %v", verr.Fields, fields)
	}
}

func TestListProductsValidation(t *testing.T) {
	tests := []struct {
		name   string
		filter ProductFilter
		fields []string
	}{
		{name: "empty filter uses defaults", filter: ProductFilter{}},
		{name: "valid platform, region and kind", filter: ProductFilter{Platform: ptr("steam"), Region: ptr("eu"), Kind: ptr("game")}},
		{name: "uppercase platform is rejected", filter: ProductFilter{Platform: ptr("Steam")}, fields: []string{"platform"}},
		{name: "unknown kind", filter: ProductFilter{Kind: ptr("book")}, fields: []string{"kind"}},
		{name: "negative min price", filter: ProductFilter{MinPriceCents: ptr(int64(-1))}, fields: []string{"min_price"}},
		{name: "min equal to max is allowed", filter: ProductFilter{MinPriceCents: ptr(int64(500)), MaxPriceCents: ptr(int64(500))}},
		{name: "min above max", filter: ProductFilter{MinPriceCents: ptr(int64(501)), MaxPriceCents: ptr(int64(500))}, fields: []string{"min_price"}},
		{name: "negative max price", filter: ProductFilter{MaxPriceCents: ptr(int64(-5))}, fields: []string{"max_price"}},
		{name: "query of one rune", filter: ProductFilter{Query: ptr("a")}, fields: []string{"q"}},
		{name: "query of two runes", filter: ProductFilter{Query: ptr("ab")}},
		{name: "query over 100 runes", filter: ProductFilter{Query: ptr(strings.Repeat("é", 101))}, fields: []string{"q"}},
		{name: "unknown sort", filter: ProductFilter{Sort: ptr("random")}, fields: []string{"sort"}},
		{name: "each allowed sort", filter: ProductFilter{Sort: ptr(SortNameAsc)}},
		{name: "page zero", filter: ProductFilter{Page: ptr(0)}, fields: []string{"page"}},
		{name: "page size zero", filter: ProductFilter{PageSize: ptr(0)}, fields: []string{"page_size"}},
		{name: "page size 60 allowed", filter: ProductFilter{PageSize: ptr(60)}},
		{name: "page size 61 rejected", filter: ProductFilter{PageSize: ptr(61)}, fields: []string{"page_size"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingCatalog{}
			_, err := NewCatalogService(repo).ListProducts(context.Background(), tc.filter)
			if len(tc.fields) == 0 {
				if err != nil {
					t.Fatalf("ListProducts() error = %v", err)
				}
				return
			}
			assertInvalidFields(t, err, tc.fields...)
			if repo.listCalled {
				t.Error("invalid filter must not reach the repository")
			}
		})
	}
}

func TestListProductsDefaultsAndOffset(t *testing.T) {
	repo := &recordingCatalog{}
	page, err := NewCatalogService(repo).ListProducts(context.Background(), ProductFilter{Page: ptr(3), PageSize: ptr(10)})
	if err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}
	if repo.lastQuery.Offset != 20 || repo.lastQuery.Limit != 10 {
		t.Errorf("offset/limit = %d/%d, want 20/10", repo.lastQuery.Offset, repo.lastQuery.Limit)
	}
	if page.Page != 3 || page.PageSize != 10 {
		t.Errorf("page echo = %d/%d", page.Page, page.PageSize)
	}

	repo = &recordingCatalog{}
	if _, err := NewCatalogService(repo).ListProducts(context.Background(), ProductFilter{}); err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}
	if repo.lastQuery.Sort != SortPopularity || repo.lastQuery.Limit != defaultPageSize || repo.lastQuery.Offset != 0 {
		t.Errorf("defaults = %+v", repo.lastQuery)
	}
}

func TestSearchValidation(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		limit  *int
		fields []string
	}{
		{name: "two characters", query: "fi"},
		{name: "whitespace only", query: "   ", fields: []string{"q"}},
		{name: "one character after trim", query: "  f  ", fields: []string{"q"}},
		{name: "100 runes allowed", query: strings.Repeat("a", 100)},
		{name: "101 runes rejected", query: strings.Repeat("a", 101), fields: []string{"q"}},
		{name: "limit zero", query: "fifa", limit: ptr(0), fields: []string{"limit"}},
		{name: "limit 20 allowed", query: "fifa", limit: ptr(20)},
		{name: "limit 21 rejected", query: "fifa", limit: ptr(21), fields: []string{"limit"}},
		{name: "bad query and bad limit", query: "x", limit: ptr(99), fields: []string{"q", "limit"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingCatalog{}
			_, err := NewCatalogService(repo).Search(context.Background(), tc.query, tc.limit)
			if len(tc.fields) == 0 {
				if err != nil {
					t.Fatalf("Search() error = %v", err)
				}
				return
			}
			assertInvalidFields(t, err, tc.fields...)
			if repo.searchCalled {
				t.Error("invalid search must not reach the repository")
			}
		})
	}
}

func TestSearchTrimsAndDefaultsLimit(t *testing.T) {
	repo := &recordingCatalog{}
	if _, err := NewCatalogService(repo).Search(context.Background(), "  fifa  ", nil); err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if repo.lastSearch != "fifa" || repo.lastLimit != defaultSearch {
		t.Errorf("search = %q limit %d, want fifa and %d", repo.lastSearch, repo.lastLimit, defaultSearch)
	}
}

func TestListOffersSortValidation(t *testing.T) {
	tests := []struct {
		name     string
		sort     *string
		wantDesc bool
		wantErr  bool
	}{
		{name: "no sort keeps ascending", sort: nil, wantDesc: false},
		{name: "price_asc", sort: ptr(SortPriceAsc), wantDesc: false},
		{name: "price_desc", sort: ptr(SortPriceDesc), wantDesc: true},
		{name: "popularity is not an offer sort", sort: ptr(SortPopularity), wantErr: true},
		{name: "empty string", sort: ptr(""), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingCatalog{}
			_, err := NewCatalogService(repo).ListOffers(context.Background(), "fifa-23", tc.sort)
			if tc.wantErr {
				assertInvalidFields(t, err, "sort")
				return
			}
			if err != nil {
				t.Fatalf("ListOffers() error = %v", err)
			}
			if repo.lastDesc != tc.wantDesc {
				t.Errorf("descending = %v, want %v", repo.lastDesc, tc.wantDesc)
			}
		})
	}
}

func TestGetProductSlugValidation(t *testing.T) {
	tests := []struct {
		slug    string
		wantErr bool
	}{
		{slug: "fifa-23-steam-eu"},
		{slug: "a"},
		{slug: "Fifa", wantErr: true},
		{slug: "fifa_23", wantErr: true},
		{slug: "../etc", wantErr: true},
		{slug: "", wantErr: true},
		{slug: strings.Repeat("a", 121), wantErr: true},
	}
	for _, tc := range tests {
		_, err := NewCatalogService(&recordingCatalog{}).GetProduct(context.Background(), tc.slug)
		if tc.wantErr {
			assertInvalidFields(t, err, "slug")
		} else if err != nil {
			t.Errorf("GetProduct(%q) error = %v", tc.slug, err)
		}
	}
}
