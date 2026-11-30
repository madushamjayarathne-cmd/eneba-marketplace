// Package seed loads fictional marketplace data. Every statement is an upsert, so running Run repeatedly converges to the same state.
package seed

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"gorm.io/gorm"
)

const currency = "EUR"

// priceFactors are percentages of MSRP. Each offer gets a different one, so deals appear.
var priceFactors = []int64{78, 85, 91, 97}

// Run seeds the catalog, offers, encrypted digital keys and homepage blocks in a single transaction.
func Run(ctx context.Context, db *gorm.DB, cipher *platform.KeyCipher) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := seedLookups(tx); err != nil {
			return err
		}
		if err := seedProducts(tx); err != nil {
			return err
		}
		if err := seedOffersAndKeys(tx, cipher); err != nil {
			return err
		}
		return seedHomepage(tx)
	})
}

func seedLookups(tx *gorm.DB) error {
	for _, p := range platformSpecs {
		if err := exec(tx, `INSERT INTO platforms (code, name) VALUES (?, ?)
			ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name`, p.Code, p.Name); err != nil {
			return fmt.Errorf("seed platform %s: %w", p.Code, err)
		}
	}
	for _, r := range regionSpecs {
		if err := exec(tx, `INSERT INTO regions (code, name) VALUES (?, ?)
			ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name`, r.Code, r.Name); err != nil {
			return fmt.Errorf("seed region %s: %w", r.Code, err)
		}
	}
	for _, s := range sellerSpecs {
		if err := exec(tx, `INSERT INTO sellers (name, rating_bp) VALUES (?, ?)
			ON CONFLICT (name) DO UPDATE SET rating_bp = EXCLUDED.rating_bp`, s.Name, s.RatingBP); err != nil {
			return fmt.Errorf("seed seller %s: %w", s.Name, err)
		}
	}
	return nil
}

func seedProducts(tx *gorm.DB) error {
	for _, p := range productSpecs {
		var platformCode *string
		if p.Platform != "" {
			platformCode = &p.Platform
		}
		if err := exec(tx, `INSERT INTO products
				(slug, name, description, kind, platform_id, region_id, image_url, msrp_cents, popularity_score)
			VALUES (?, ?, ?, ?, (SELECT id FROM platforms WHERE code = ?), (SELECT id FROM regions WHERE code = ?), ?, ?, ?)
			ON CONFLICT (slug) DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				kind = EXCLUDED.kind,
				platform_id = EXCLUDED.platform_id,
				region_id = EXCLUDED.region_id,
				image_url = EXCLUDED.image_url,
				msrp_cents = EXCLUDED.msrp_cents,
				popularity_score = EXCLUDED.popularity_score`,
			p.Slug, p.Name, p.Description, p.Kind, platformCode, p.Region,
			placeholderURL(p.Name, 600, 338), p.MSRPCents, p.Popularity,
		); err != nil {
			return fmt.Errorf("seed product %s: %w", p.Slug, err)
		}
	}
	return nil
}

// seedOffersAndKeys gives each product 2–4 offers from distinct sellers.
// Keys are created only up to each offer's target, so reruns add nothing.
func seedOffersAndKeys(tx *gorm.DB, cipher *platform.KeyCipher) error {
	for pi, p := range productSpecs {
		offerCount := 2 + pi%3
		for j := 0; j < offerCount; j++ {
			sellerIdx := (pi + j) % len(sellerSpecs)
			seller := sellerSpecs[sellerIdx]
			price := offerPrice(p.MSRPCents, priceFactors[(pi+j)%len(priceFactors)])

			if err := exec(tx, `INSERT INTO offers (product_id, seller_id, price_cents, currency, is_active)
				VALUES ((SELECT id FROM products WHERE slug = ?), (SELECT id FROM sellers WHERE name = ?), ?, ?, true)
				ON CONFLICT (product_id, seller_id) DO UPDATE SET
					price_cents = EXCLUDED.price_cents,
					currency = EXCLUDED.currency,
					is_active = EXCLUDED.is_active`,
				p.Slug, seller.Name, price, currency,
			); err != nil {
				return fmt.Errorf("seed offer %s/%s: %w", p.Slug, seller.Name, err)
			}

			var offerID string
			if err := tx.Raw(`SELECT id::text FROM offers
				WHERE product_id = (SELECT id FROM products WHERE slug = ?)
				  AND seller_id = (SELECT id FROM sellers WHERE name = ?)`, p.Slug, seller.Name).Row().Scan(&offerID); err != nil {
				return fmt.Errorf("resolve offer %s/%s: %w", p.Slug, seller.Name, err)
			}
			if err := seedKeys(tx, cipher, offerID, keyTarget(p.Slug, pi, j), keyPlainPrefix(p.Slug, seller.KeyPrefix)); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedKeys(tx *gorm.DB, cipher *platform.KeyCipher, offerID string, target int, prefix string) error {
	var existing int
	if err := tx.Raw(`SELECT count(*) FROM digital_keys WHERE offer_id = ?`, offerID).Row().Scan(&existing); err != nil {
		return fmt.Errorf("count keys: %w", err)
	}
	for n := existing + 1; n <= target; n++ {
		ciphertext, nonce, err := cipher.Encrypt([]byte(fmt.Sprintf("%s-%04d", prefix, n)))
		if err != nil {
			return fmt.Errorf("encrypt key: %w", err)
		}
		if err := exec(tx, `INSERT INTO digital_keys (offer_id, ciphertext, nonce, status)
			VALUES (?, ?, ?, 'available')`, offerID, ciphertext, nonce); err != nil {
			return fmt.Errorf("insert key: %w", err)
		}
	}
	return nil
}

func seedHomepage(tx *gorm.DB) error {
	for _, b := range homeBlockSpecs {
		config := `{}`
		if b.Type == "product_row" {
			config = fmt.Sprintf(`{"rule":%q,"limit":%d}`, b.Rule, b.Limit)
		}

		var blockID string
		if err := tx.Raw(`INSERT INTO homepage_blocks (key, type, title, position, is_enabled, config)
			VALUES (?, ?, ?, ?, true, CAST(? AS jsonb))
			ON CONFLICT (key) DO UPDATE SET
				type = EXCLUDED.type,
				title = EXCLUDED.title,
				position = EXCLUDED.position,
				is_enabled = EXCLUDED.is_enabled,
				config = EXCLUDED.config
			RETURNING id::text`, b.Key, b.Type, b.Title, b.Position, config).Row().Scan(&blockID); err != nil {
			return fmt.Errorf("seed block %s: %w", b.Key, err)
		}

		if err := exec(tx, `DELETE FROM homepage_block_items WHERE block_id = ?`, blockID); err != nil {
			return fmt.Errorf("clear block items %s: %w", b.Key, err)
		}
		for i, banner := range b.Banners {
			if err := exec(tx, `INSERT INTO homepage_block_items
					(block_id, position, banner_title, banner_image_url, banner_link)
				VALUES (?, ?, ?, ?, ?)`,
				blockID, i+1, banner.Title, placeholderURL(banner.Title, 1200, 400), banner.Link,
			); err != nil {
				return fmt.Errorf("seed banner %s: %w", b.Key, err)
			}
		}
		for i, slug := range b.Curated {
			if err := exec(tx, `INSERT INTO homepage_block_items (block_id, position, product_id)
				VALUES (?, ?, (SELECT id FROM products WHERE slug = ?))`, blockID, i+1, slug); err != nil {
				return fmt.Errorf("seed curated item %s: %w", b.Key, err)
			}
		}
	}
	return nil
}

// keyTarget returns how many keys an offer should hold. Zero for the sold-out product.
func keyTarget(slug string, pi, j int) int {
	if slug == soldOutSlug {
		return 0
	}
	return 2 + (pi+j)%4
}

// offerPrice returns the MSRP share rounded down to the nearest 100 and minus 1 cent, for example 3999 → 3099.
func offerPrice(msrp, factor int64) int64 {
	raw := msrp * factor / 100
	price := (raw/100)*100 - 1
	if price < 0 {
		return 0
	}
	return price
}

func keyPlainPrefix(slug, sellerPrefix string) string {
	return fmt.Sprintf("FAKE-%s-%s", strings.ToUpper(slug), sellerPrefix)
}

func placeholderURL(text string, w, h int) string {
	return fmt.Sprintf("https://placehold.co/%dx%d?text=%s", w, h, url.QueryEscape(text))
}

func exec(tx *gorm.DB, sql string, args ...any) error {
	return tx.Exec(sql, args...).Error
}
