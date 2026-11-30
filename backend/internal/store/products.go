// Package store implements the service repository interfaces with PostgreSQL via GORM.
// All user input is passed as bound parameters. Sort clauses come from a fixed allow-list.
package store

import (
	"strings"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
)

// pricedCTE aggregates active offers per product. A product without active offers is invisible to buyers.
const pricedCTE = `WITH priced AS (
    SELECT product_id,
           MIN(price_cents) AS min_price_cents,
           (ARRAY_AGG(currency ORDER BY price_cents, id))[1] AS currency,
           COUNT(*) AS offers_count
    FROM offers
    WHERE is_active
    GROUP BY product_id
)`

const productSelect = `SELECT p.id::text AS id, p.slug, p.name, p.description, p.kind,
       pl.code AS platform_code, pl.name AS platform_name,
       rg.code AS region_code, rg.name AS region_name,
       p.image_url, p.msrp_cents, p.popularity_score,
       pr.min_price_cents, pr.currency, pr.offers_count`

const productFrom = `FROM products p
JOIN priced pr ON pr.product_id = p.id
LEFT JOIN platforms pl ON pl.id = p.platform_id
LEFT JOIN regions rg ON rg.id = p.region_id`

// productRow is the flat scan target shared by catalog, search and homepage queries.
type productRow struct {
	ID              string
	Slug            string
	Name            string
	Description     string
	Kind            string
	PlatformCode    *string
	PlatformName    *string
	RegionCode      *string
	RegionName      *string
	ImageURL        *string
	MSRPCents       *int64 `gorm:"column:msrp_cents"`
	PopularityScore int
	MinPriceCents   int64
	Currency        string
	OffersCount     int
}

func (r productRow) toSummary() service.ProductSummary {
	s := service.ProductSummary{
		ID:              r.ID,
		Slug:            r.Slug,
		Name:            r.Name,
		Kind:            r.Kind,
		ImageURL:        r.ImageURL,
		MSRPCents:       r.MSRPCents,
		PopularityScore: r.PopularityScore,
		MinPriceCents:   r.MinPriceCents,
		Currency:        r.Currency,
		OffersCount:     r.OffersCount,
	}
	if r.PlatformCode != nil && r.PlatformName != nil {
		s.Platform = &service.Platform{Code: *r.PlatformCode, Name: *r.PlatformName}
	}
	if r.RegionCode != nil && r.RegionName != nil {
		s.Region = &service.Region{Code: *r.RegionCode, Name: *r.RegionName}
	}
	return s
}

func toSummaries(rows []productRow) []service.ProductSummary {
	out := make([]service.ProductSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toSummary())
	}
	return out
}

// escapeLike protects user text from acting as LIKE wildcards.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// nameMatch matches typo-tolerant trigram similarity, or every word as a case-insensitive substring.
// This keeps word-order-insensitive partial matches working alongside typos.
func nameMatch(query string) (string, []any) {
	tokens := strings.Fields(query)
	clauses := make([]string, 0, len(tokens))
	args := []any{query}
	for _, tok := range tokens {
		clauses = append(clauses, "p.name ILIKE ?")
		args = append(args, "%"+escapeLike(tok)+"%")
	}
	cond := "(p.name % ?"
	if len(clauses) > 0 {
		cond += " OR (" + strings.Join(clauses, " AND ") + ")"
	}
	cond += ")"
	return cond, args
}
