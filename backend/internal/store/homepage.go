package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"gorm.io/gorm"
)

type HomepageStore struct {
	db *gorm.DB
}

func NewHomepageStore(db *gorm.DB) *HomepageStore {
	return &HomepageStore{db: db}
}

type blockRow struct {
	ID       string
	Key      string
	Type     string
	Title    string
	Position int
	Config   string
}

// blockConfig is the JSON stored in homepage_blocks.config, for example {"rule":"popularity","limit":6}.
type blockConfig struct {
	Rule  string `json:"rule"`
	Limit int    `json:"limit"`
}

func (r blockRow) toMeta() (service.HomeBlockMeta, error) {
	var cfg blockConfig
	if err := json.Unmarshal([]byte(r.Config), &cfg); err != nil {
		return service.HomeBlockMeta{}, fmt.Errorf("parse config of block %s: %w", r.Key, err)
	}
	return service.HomeBlockMeta{
		ID:       r.ID,
		Key:      r.Key,
		Type:     r.Type,
		Title:    r.Title,
		Position: r.Position,
		Rule:     cfg.Rule,
		Limit:    cfg.Limit,
	}, nil
}

const blockColumns = `SELECT id::text AS id, key, type, title, position, config::text AS config
FROM homepage_blocks`

func (s *HomepageStore) ListEnabledBlocks(ctx context.Context) ([]service.HomeBlockMeta, error) {
	var rows []blockRow
	err := s.db.WithContext(ctx).Raw(blockColumns + ` WHERE is_enabled ORDER BY position ASC, key ASC`).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list blocks: %w", err)
	}
	out := make([]service.HomeBlockMeta, 0, len(rows))
	for _, r := range rows {
		meta, err := r.toMeta()
		if err != nil {
			return nil, err
		}
		out = append(out, meta)
	}
	return out, nil
}

func (s *HomepageStore) GetEnabledBlock(ctx context.Context, key string) (service.HomeBlockMeta, error) {
	var rows []blockRow
	err := s.db.WithContext(ctx).Raw(blockColumns+` WHERE key = ? AND is_enabled`, key).Scan(&rows).Error
	if err != nil {
		return service.HomeBlockMeta{}, fmt.Errorf("get block: %w", err)
	}
	if len(rows) == 0 {
		return service.HomeBlockMeta{}, service.ErrNotFound
	}
	return rows[0].toMeta()
}

func (s *HomepageStore) ListBanners(ctx context.Context, blockID string) ([]service.Banner, error) {
	var rows []service.Banner
	sqlText := `SELECT COALESCE(banner_title, '') AS title,
       COALESCE(banner_image_url, '') AS image_url,
       COALESCE(banner_link, '') AS link
FROM homepage_block_items
WHERE block_id = ?::uuid
ORDER BY position ASC`
	if err := s.db.WithContext(ctx).Raw(sqlText, blockID).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("list banners: %w", err)
	}
	if rows == nil {
		rows = []service.Banner{}
	}
	return rows, nil
}

func (s *HomepageStore) TopByPopularity(ctx context.Context, limit int) ([]service.ProductSummary, error) {
	sqlText := pricedCTE + " " + productSelect + " " + productFrom +
		" ORDER BY p.popularity_score DESC, p.name ASC, p.id ASC LIMIT ?"
	return s.queryProducts(ctx, sqlText, limit)
}

// TopByDiscount ranks by the percentage gap between MSRP and the cheapest active offer.
func (s *HomepageStore) TopByDiscount(ctx context.Context, limit int) ([]service.ProductSummary, error) {
	sqlText := pricedCTE + " " + productSelect + " " + productFrom +
		" WHERE p.msrp_cents IS NOT NULL AND p.msrp_cents > pr.min_price_cents" +
		" ORDER BY (p.msrp_cents - pr.min_price_cents)::float8 / p.msrp_cents DESC, p.name ASC, p.id ASC LIMIT ?"
	return s.queryProducts(ctx, sqlText, limit)
}

// CuratedProducts returns the products an editor placed in the block, in position order.
func (s *HomepageStore) CuratedProducts(ctx context.Context, blockID string, limit int) ([]service.ProductSummary, error) {
	sqlText := pricedCTE + " " + productSelect + " " + productFrom +
		" JOIN homepage_block_items bi ON bi.product_id = p.id AND bi.block_id = ?::uuid" +
		" ORDER BY bi.position ASC LIMIT ?"
	rows, err := s.queryRows(ctx, sqlText, blockID, limit)
	if err != nil {
		return nil, err
	}
	return toSummaries(rows), nil
}

func (s *HomepageStore) queryProducts(ctx context.Context, sqlText string, limit int) ([]service.ProductSummary, error) {
	rows, err := s.queryRows(ctx, sqlText, limit)
	if err != nil {
		return nil, err
	}
	return toSummaries(rows), nil
}

func (s *HomepageStore) queryRows(ctx context.Context, sqlText string, args ...any) ([]productRow, error) {
	var rows []productRow
	if err := s.db.WithContext(ctx).Raw(sqlText, args...).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	return rows, nil
}
