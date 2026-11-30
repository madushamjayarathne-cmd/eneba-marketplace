package service

import "context"

type Platform struct {
	Code string
	Name string
}

type Region struct {
	Code string
	Name string
}

// ProductSummary is the card shape used in catalog lists, search and homepage rows.
type ProductSummary struct {
	ID              string
	Slug            string
	Name            string
	Kind            string
	Platform        *Platform
	Region          *Region
	ImageURL        *string
	MSRPCents       *int64
	PopularityScore int
	MinPriceCents   int64
	Currency        string
	OffersCount     int
}

type ProductDetail struct {
	ProductSummary
	Description string
}

type Offer struct {
	ID         string
	SellerID   string
	SellerName string
	PriceCents int64
	Currency   string
	InStock    bool
}

type SearchHit struct {
	Slug  string
	Name  string
	Score float64
}

type ProductFilter struct {
	Platform      *string
	Region        *string
	Kind          *string
	MinPriceCents *int64
	MaxPriceCents *int64
	Query         *string
	Sort          *string
	Page          *int
	PageSize      *int
}

// ProductQuery is a validated, normalised filter ready for the store.
type ProductQuery struct {
	Platform      string
	Region        string
	Kind          string
	MinPriceCents *int64
	MaxPriceCents *int64
	Query         string
	Sort          string
	Limit         int
	Offset        int
}

type ProductPage struct {
	Items    []ProductSummary
	Page     int
	PageSize int
	Total    int64
}

type CatalogRepository interface {
	ListPlatforms(ctx context.Context) ([]Platform, error)
	ListRegions(ctx context.Context) ([]Region, error)
	ListProducts(ctx context.Context, q ProductQuery) ([]ProductSummary, int64, error)
	SearchProducts(ctx context.Context, query string, limit int) ([]SearchHit, error)
	GetProductBySlug(ctx context.Context, slug string) (ProductDetail, error)
	ListOffers(ctx context.Context, productID string, descending bool) ([]Offer, error)
}

type HomeBlockMeta struct {
	ID       string
	Key      string
	Type     string
	Title    string
	Position int
	Rule     string
	Limit    int
}

type Banner struct {
	Title    string
	ImageURL string
	Link     string
}

type HomeBlock struct {
	HomeBlockMeta
	Banners  []Banner
	Products []ProductSummary
}

type HomepageRepository interface {
	ListEnabledBlocks(ctx context.Context) ([]HomeBlockMeta, error)
	GetEnabledBlock(ctx context.Context, key string) (HomeBlockMeta, error)
	ListBanners(ctx context.Context, blockID string) ([]Banner, error)
	TopByPopularity(ctx context.Context, limit int) ([]ProductSummary, error)
	TopByDiscount(ctx context.Context, limit int) ([]ProductSummary, error)
	CuratedProducts(ctx context.Context, blockID string, limit int) ([]ProductSummary, error)
}
