package service

import (
	"context"
	"fmt"
	"regexp"
)

var blockKeyPattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

const (
	RulePopularity = "popularity"
	RuleDiscount   = "discount"
	RuleCurated    = "curated"

	TypeBanner     = "banner"
	TypeProductRow = "product_row"
)

type HomepageService struct {
	repo HomepageRepository
}

func NewHomepageService(repo HomepageRepository) *HomepageService {
	return &HomepageService{repo: repo}
}

func (s *HomepageService) ListBlocks(ctx context.Context) ([]HomeBlockMeta, error) {
	return s.repo.ListEnabledBlocks(ctx)
}

// GetBlock builds one block with its own query. Each block resolves independently,
// so a failure in one block cannot break the others.
func (s *HomepageService) GetBlock(ctx context.Context, key string) (HomeBlock, error) {
	if !blockKeyPattern.MatchString(key) {
		verr := newValidationError()
		verr.Fields["key"] = "must be lowercase letters, digits or underscores"
		return HomeBlock{}, verr
	}

	meta, err := s.repo.GetEnabledBlock(ctx, key)
	if err != nil {
		return HomeBlock{}, err
	}
	block := HomeBlock{HomeBlockMeta: meta}

	switch meta.Type {
	case TypeBanner:
		block.Banners, err = s.repo.ListBanners(ctx, meta.ID)
	case TypeProductRow:
		block.Products, err = s.productsForRule(ctx, meta)
	default:
		err = fmt.Errorf("block %s has unknown type %q", meta.Key, meta.Type)
	}
	if err != nil {
		return HomeBlock{}, err
	}
	return block, nil
}

func (s *HomepageService) productsForRule(ctx context.Context, meta HomeBlockMeta) ([]ProductSummary, error) {
	switch meta.Rule {
	case RulePopularity:
		return s.repo.TopByPopularity(ctx, meta.Limit)
	case RuleDiscount:
		return s.repo.TopByDiscount(ctx, meta.Limit)
	case RuleCurated:
		return s.repo.CuratedProducts(ctx, meta.ID, meta.Limit)
	default:
		return nil, fmt.Errorf("block %s has unknown rule %q", meta.Key, meta.Rule)
	}
}
