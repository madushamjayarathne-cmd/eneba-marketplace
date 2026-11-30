package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	SortPriceAsc   = "price_asc"
	SortPriceDesc  = "price_desc"
	SortNameAsc    = "name_asc"
	SortPopularity = "popularity"

	defaultPageSize = 24
	maxPageSize     = 60
	defaultSearch   = 8
	maxSearch       = 20
	minQueryRunes   = 2
	maxQueryRunes   = 100
)

var (
	codePattern = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)
	slugPattern = regexp.MustCompile(`^[a-z0-9-]{1,120}$`)
	validKinds  = map[string]bool{"game": true, "gift_card": true, "subscription": true}
	validSorts  = map[string]bool{SortPriceAsc: true, SortPriceDesc: true, SortNameAsc: true, SortPopularity: true}
)

type CatalogService struct {
	repo CatalogRepository
}

func NewCatalogService(repo CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) ListPlatforms(ctx context.Context) ([]Platform, error) {
	return s.repo.ListPlatforms(ctx)
}

func (s *CatalogService) ListRegions(ctx context.Context) ([]Region, error) {
	return s.repo.ListRegions(ctx)
}

func (s *CatalogService) ListProducts(ctx context.Context, f ProductFilter) (ProductPage, error) {
	verr := newValidationError()
	q := ProductQuery{Sort: SortPopularity}

	q.Platform = optionalCode(f.Platform, "platform", verr)
	q.Region = optionalCode(f.Region, "region", verr)

	if f.Kind != nil {
		if !validKinds[*f.Kind] {
			verr.Fields["kind"] = "must be one of game, gift_card, subscription"
		} else {
			q.Kind = *f.Kind
		}
	}

	if f.MinPriceCents != nil && *f.MinPriceCents < 0 {
		verr.Fields["min_price"] = "must be zero or greater"
	}
	if f.MaxPriceCents != nil && *f.MaxPriceCents < 0 {
		verr.Fields["max_price"] = "must be zero or greater"
	}
	if f.MinPriceCents != nil && f.MaxPriceCents != nil && *f.MinPriceCents > *f.MaxPriceCents {
		verr.Fields["min_price"] = "must not be greater than max_price"
	}
	q.MinPriceCents = f.MinPriceCents
	q.MaxPriceCents = f.MaxPriceCents

	if f.Query != nil {
		text := strings.TrimSpace(*f.Query)
		if n := utf8.RuneCountInString(text); n > maxQueryRunes {
			verr.Fields["q"] = fmt.Sprintf("must be at most %d characters", maxQueryRunes)
		} else if n > 0 && n < minQueryRunes {
			verr.Fields["q"] = fmt.Sprintf("must be at least %d characters", minQueryRunes)
		}
		q.Query = text
	}

	if f.Sort != nil {
		if !validSorts[*f.Sort] {
			verr.Fields["sort"] = "must be one of price_asc, price_desc, name_asc, popularity"
		} else {
			q.Sort = *f.Sort
		}
	}

	page := 1
	if f.Page != nil {
		page = *f.Page
	}
	if page < 1 {
		verr.Fields["page"] = "must be 1 or greater"
	}
	pageSize := defaultPageSize
	if f.PageSize != nil {
		pageSize = *f.PageSize
	}
	if pageSize < 1 || pageSize > maxPageSize {
		verr.Fields["page_size"] = fmt.Sprintf("must be between 1 and %d", maxPageSize)
	}

	if len(verr.Fields) > 0 {
		return ProductPage{}, verr
	}

	q.Limit = pageSize
	q.Offset = (page - 1) * pageSize

	items, total, err := s.repo.ListProducts(ctx, q)
	if err != nil {
		return ProductPage{}, err
	}
	return ProductPage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

func (s *CatalogService) Search(ctx context.Context, rawQuery string, limit *int) ([]SearchHit, error) {
	verr := newValidationError()
	query := strings.TrimSpace(rawQuery)
	if n := utf8.RuneCountInString(query); n < minQueryRunes {
		verr.Fields["q"] = fmt.Sprintf("must be at least %d characters", minQueryRunes)
	} else if n > maxQueryRunes {
		verr.Fields["q"] = fmt.Sprintf("must be at most %d characters", maxQueryRunes)
	}

	n := defaultSearch
	if limit != nil {
		n = *limit
	}
	if n < 1 || n > maxSearch {
		verr.Fields["limit"] = fmt.Sprintf("must be between 1 and %d", maxSearch)
	}
	if len(verr.Fields) > 0 {
		return nil, verr
	}
	return s.repo.SearchProducts(ctx, query, n)
}

func (s *CatalogService) GetProduct(ctx context.Context, slug string) (ProductDetail, error) {
	if !slugPattern.MatchString(slug) {
		verr := newValidationError()
		verr.Fields["slug"] = "must be lowercase letters, digits or hyphens"
		return ProductDetail{}, verr
	}
	return s.repo.GetProductBySlug(ctx, slug)
}

func (s *CatalogService) ListOffers(ctx context.Context, slug string, sort *string) ([]Offer, error) {
	product, err := s.GetProduct(ctx, slug)
	if err != nil {
		return nil, err
	}
	descending := false
	if sort != nil {
		switch *sort {
		case SortPriceAsc:
		case SortPriceDesc:
			descending = true
		default:
			verr := newValidationError()
			verr.Fields["sort"] = "must be price_asc or price_desc"
			return nil, verr
		}
	}
	return s.repo.ListOffers(ctx, product.ID, descending)
}

func optionalCode(v *string, field string, verr *ValidationError) string {
	if v == nil {
		return ""
	}
	if !codePattern.MatchString(*v) {
		verr.Fields[field] = "must be a lowercase code such as pc or eu"
		return ""
	}
	return *v
}
