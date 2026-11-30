package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"gorm.io/gorm"
)

var productOrder = map[string]string{
	service.SortPriceAsc:   `pr.min_price_cents ASC, p.name COLLATE "C" ASC, p.id ASC`,
	service.SortPriceDesc:  `pr.min_price_cents DESC, p.name COLLATE "C" ASC, p.id ASC`,
	service.SortNameAsc:    `p.name COLLATE "C" ASC, p.id ASC`,
	service.SortPopularity: `p.popularity_score DESC, p.name COLLATE "C" ASC, p.id ASC`,
}

type CatalogStore struct {
	db *gorm.DB
}

func NewCatalogStore(db *gorm.DB) *CatalogStore {
	return &CatalogStore{db: db}
}

type codeNameRow struct {
	Code string
	Name string
}

type offerRow struct {
	ID         string
	SellerID   string
	SellerName string
	PriceCents int64
	Currency   string
	InStock    bool
}

type searchRow struct {
	Slug  string
	Name  string
	Score float64
}

func (s *CatalogStore) ListPlatforms(ctx context.Context) ([]service.Platform, error) {
	var rows []codeNameRow
	err := s.db.WithContext(ctx).Raw(`SELECT code, name FROM platforms ORDER BY name`).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list platforms: %w", err)
	}
	out := make([]service.Platform, 0, len(rows))
	for _, r := range rows {
		out = append(out, service.Platform{Code: r.Code, Name: r.Name})
	}
	return out, nil
}

func (s *CatalogStore) ListRegions(ctx context.Context) ([]service.Region, error) {
	var rows []codeNameRow
	err := s.db.WithContext(ctx).Raw(`SELECT code, name FROM regions ORDER BY name`).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list regions: %w", err)
	}
	out := make([]service.Region, 0, len(rows))
	for _, r := range rows {
		out = append(out, service.Region{Code: r.Code, Name: r.Name})
	}
	return out, nil
}

// ListProducts returns one page of visible products and the total number matching the filters.
func (s *CatalogStore) ListProducts(ctx context.Context, q service.ProductQuery) ([]service.ProductSummary, int64, error) {
	conds, args := []string{}, []any{}
	if q.Platform != "" {
		conds = append(conds, "pl.code = ?")
		args = append(args, q.Platform)
	}
	if q.Region != "" {
		conds = append(conds, "rg.code = ?")
		args = append(args, q.Region)
	}
	if q.Kind != "" {
		conds = append(conds, "p.kind = ?")
		args = append(args, q.Kind)
	}
	if q.MinPriceCents != nil {
		conds = append(conds, "pr.min_price_cents >= ?")
		args = append(args, *q.MinPriceCents)
	}
	if q.MaxPriceCents != nil {
		conds = append(conds, "pr.min_price_cents <= ?")
		args = append(args, *q.MaxPriceCents)
	}
	if q.Query != "" {
		cond, qargs := nameMatch(q.Query)
		conds = append(conds, cond)
		args = append(args, qargs...)
	}
	where := "TRUE"
	if len(conds) > 0 {
		where = strings.Join(conds, " AND ")
	}

	var total int64
	countSQL := pricedCTE + " SELECT COUNT(*) " + productFrom + " WHERE " + where
	if err := s.db.WithContext(ctx).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	order, ok := productOrder[q.Sort]
	if !ok {
		return nil, 0, fmt.Errorf("unsupported sort %q", q.Sort)
	}
	listSQL := pricedCTE + " " + productSelect + " " + productFrom +
		" WHERE " + where + " ORDER BY " + order + " LIMIT ? OFFSET ?"
	listArgs := append(append([]any{}, args...), q.Limit, q.Offset)

	var rows []productRow
	if err := s.db.WithContext(ctx).Raw(listSQL, listArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return toSummaries(rows), total, nil
}

// SearchProducts ranks exact prefix matches first, then trigram similarity.
func (s *CatalogStore) SearchProducts(ctx context.Context, query string, limit int) ([]service.SearchHit, error) {
	cond, condArgs := nameMatch(query)
	sqlText := pricedCTE + ` SELECT p.slug, p.name, similarity(p.name, ?)::float8 AS score ` +
		productFrom + ` WHERE ` + cond +
		` ORDER BY (p.name ILIKE ?) DESC, similarity(p.name, ?) DESC, p.name ASC, p.id ASC LIMIT ?`

	args := []any{query}
	args = append(args, condArgs...)
	args = append(args, escapeLike(query)+"%", query, limit)

	var rows []searchRow
	if err := s.db.WithContext(ctx).Raw(sqlText, args...).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("search products: %w", err)
	}
	out := make([]service.SearchHit, 0, len(rows))
	for _, r := range rows {
		out = append(out, service.SearchHit{Slug: r.Slug, Name: r.Name, Score: r.Score})
	}
	return out, nil
}

func (s *CatalogStore) GetProductBySlug(ctx context.Context, slug string) (service.ProductDetail, error) {
	var rows []productRow
	sqlText := pricedCTE + " " + productSelect + " " + productFrom + " WHERE p.slug = ?"
	if err := s.db.WithContext(ctx).Raw(sqlText, slug).Scan(&rows).Error; err != nil {
		return service.ProductDetail{}, fmt.Errorf("get product: %w", err)
	}
	if len(rows) == 0 {
		return service.ProductDetail{}, service.ErrNotFound
	}
	return service.ProductDetail{
		ProductSummary: rows[0].toSummary(),
		Description:    rows[0].Description,
	}, nil
}

// ListOffers never exposes stock counts. InStock is a boolean derived from available keys.
func (s *CatalogStore) ListOffers(ctx context.Context, productID string, descending bool) ([]service.Offer, error) {
	direction := "ASC"
	if descending {
		direction = "DESC"
	}
	sqlText := `SELECT o.id::text AS id, s.id::text AS seller_id, s.name AS seller_name,
       o.price_cents, o.currency,
       EXISTS (SELECT 1 FROM digital_keys k WHERE k.offer_id = o.id AND k.status = 'available') AS in_stock
FROM offers o
JOIN sellers s ON s.id = o.seller_id
WHERE o.product_id = ?::uuid AND o.is_active
ORDER BY o.price_cents ` + direction + `, s.name ASC, o.id ASC`

	var rows []offerRow
	if err := s.db.WithContext(ctx).Raw(sqlText, productID).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("list offers: %w", err)
	}
	out := make([]service.Offer, 0, len(rows))
	for _, r := range rows {
		out = append(out, service.Offer{
			ID:         r.ID,
			SellerID:   r.SellerID,
			SellerName: r.SellerName,
			PriceCents: r.PriceCents,
			Currency:   r.Currency,
			InStock:    r.InStock,
		})
	}
	return out, nil
}
