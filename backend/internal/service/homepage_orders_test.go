package service

import (
	"context"
	"errors"
	"testing"
)

type fakeHomepage struct {
	HomepageRepository
	block      HomeBlockMeta
	calledWith []string
	popular    int
	discount   int
	curated    int
}

func (f *fakeHomepage) GetEnabledBlock(_ context.Context, key string) (HomeBlockMeta, error) {
	if key != f.block.Key {
		return HomeBlockMeta{}, ErrNotFound
	}
	return f.block, nil
}

func (f *fakeHomepage) ListBanners(_ context.Context, blockID string) ([]Banner, error) {
	f.calledWith = append(f.calledWith, "banners")
	return []Banner{{Title: "Summer sale"}}, nil
}

func (f *fakeHomepage) TopByPopularity(_ context.Context, limit int) ([]ProductSummary, error) {
	f.popular = limit
	return []ProductSummary{{ID: "p1"}}, nil
}

func (f *fakeHomepage) TopByDiscount(_ context.Context, limit int) ([]ProductSummary, error) {
	f.discount = limit
	return nil, nil
}

func (f *fakeHomepage) CuratedProducts(_ context.Context, blockID string, limit int) ([]ProductSummary, error) {
	f.curated = limit
	return nil, nil
}

func TestGetBlockDispatchesByTypeAndRule(t *testing.T) {
	tests := []struct {
		name       string
		meta       HomeBlockMeta
		wantBanner bool
		wantRule   string
	}{
		{name: "banner block loads banners", meta: HomeBlockMeta{ID: "1", Key: "hero", Type: TypeBanner}, wantBanner: true},
		{name: "popularity rule", meta: HomeBlockMeta{ID: "2", Key: "best", Type: TypeProductRow, Rule: RulePopularity, Limit: 8}, wantRule: "popularity"},
		{name: "discount rule", meta: HomeBlockMeta{ID: "3", Key: "deals", Type: TypeProductRow, Rule: RuleDiscount, Limit: 4}, wantRule: "discount"},
		{name: "curated rule", meta: HomeBlockMeta{ID: "4", Key: "picks", Type: TypeProductRow, Rule: RuleCurated, Limit: 6}, wantRule: "curated"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeHomepage{block: tc.meta}
			block, err := NewHomepageService(repo).GetBlock(context.Background(), tc.meta.Key)
			if err != nil {
				t.Fatalf("GetBlock() error = %v", err)
			}
			if tc.wantBanner {
				if len(block.Banners) != 1 || len(block.Products) != 0 {
					t.Errorf("banner block = %+v", block)
				}
				return
			}
			if len(block.Banners) != 0 {
				t.Errorf("product row should not load banners")
			}
			switch tc.wantRule {
			case "popularity":
				if repo.popular != tc.meta.Limit {
					t.Errorf("popularity limit = %d, want %d", repo.popular, tc.meta.Limit)
				}
			case "discount":
				if repo.discount != tc.meta.Limit {
					t.Errorf("discount limit = %d, want %d", repo.discount, tc.meta.Limit)
				}
			case "curated":
				if repo.curated != tc.meta.Limit {
					t.Errorf("curated limit = %d, want %d", repo.curated, tc.meta.Limit)
				}
			}
		})
	}
}

func TestGetBlockFailures(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		meta    HomeBlockMeta
		wantErr error
		wantKey bool
	}{
		{name: "invalid key format", key: "Hero-Block", wantKey: true},
		{name: "key too long", key: repeat('a', 65), wantKey: true},
		{name: "missing or disabled block", key: "gone", meta: HomeBlockMeta{Key: "hero"}, wantErr: ErrNotFound},
		{name: "unknown type", key: "weird", meta: HomeBlockMeta{Key: "weird", Type: "video"}},
		{name: "unknown rule", key: "rules", meta: HomeBlockMeta{Key: "rules", Type: TypeProductRow, Rule: "random"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeHomepage{block: tc.meta}
			_, err := NewHomepageService(repo).GetBlock(context.Background(), tc.key)
			switch {
			case tc.wantKey:
				assertInvalidFields(t, err, "key")
			case tc.wantErr != nil:
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("error = %v, want %v", err, tc.wantErr)
				}
			default:
				if err == nil {
					t.Error("error = nil, want an unknown type or rule error")
				}
			}
		})
	}
}

type fakeOrders struct {
	OrderRepository
	listCalled bool
	getCalled  bool
}

func (f *fakeOrders) ListOrders(_ context.Context, _ string, _, _ int) ([]OrderSummary, int, error) {
	f.listCalled = true
	return nil, 0, nil
}

func (f *fakeOrders) GetOrder(_ context.Context, _, orderID string) (Order, error) {
	f.getCalled = true
	if orderID == "11111111-1111-4111-8111-111111111111" {
		return Order{ID: orderID}, nil
	}
	return Order{}, ErrNotFound
}

func TestListOrdersPaginationValidation(t *testing.T) {
	tests := []struct {
		name     string
		q        OrderListQuery
		wantPage int
		wantSize int
		fields   []string
	}{
		{name: "defaults", q: OrderListQuery{}, wantPage: 1, wantSize: defaultOrderPageSize},
		{name: "explicit page and size", q: OrderListQuery{Page: ptr(2), PageSize: ptr(50)}, wantPage: 2, wantSize: 50},
		{name: "page zero", q: OrderListQuery{Page: ptr(0)}, fields: []string{"page"}},
		{name: "page at maximum", q: OrderListQuery{Page: ptr(maxOrderPage)}, wantPage: maxOrderPage, wantSize: defaultOrderPageSize},
		{name: "page over maximum", q: OrderListQuery{Page: ptr(maxOrderPage + 1)}, fields: []string{"page"}},
		{name: "page size zero", q: OrderListQuery{PageSize: ptr(0)}, fields: []string{"page_size"}},
		{name: "page size 51", q: OrderListQuery{PageSize: ptr(51)}, fields: []string{"page_size"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeOrders{}
			page, err := NewOrdersService(repo).ListOrders(context.Background(), "user-1", tc.q)
			if len(tc.fields) > 0 {
				assertInvalidFields(t, err, tc.fields...)
				if repo.listCalled {
					t.Error("invalid pagination must not reach the repository")
				}
				return
			}
			if err != nil {
				t.Fatalf("ListOrders() error = %v", err)
			}
			if page.Page != tc.wantPage || page.PageSize != tc.wantSize {
				t.Errorf("page = %d size = %d, want %d/%d", page.Page, page.PageSize, tc.wantPage, tc.wantSize)
			}
		})
	}
}

func TestGetOrderMalformedIDIsNotFoundWithoutLookup(t *testing.T) {
	repo := &fakeOrders{}
	svc := NewOrdersService(repo)

	_, err := svc.GetOrder(context.Background(), "user-1", "not-a-uuid")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
	if repo.getCalled {
		t.Error("malformed ID must not reach the repository")
	}

	_, err = svc.GetOrder(context.Background(), "user-2", "11111111-1111-4111-8111-111111111111")
	if err != nil {
		t.Errorf("valid ID error = %v", err)
	}
}
