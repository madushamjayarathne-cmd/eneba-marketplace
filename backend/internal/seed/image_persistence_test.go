package seed_test

import (
	"context"
	"testing"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/seed"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/migrations"
	"github.com/stretchr/testify/require"
)

// This test uses the dedicated test database and rolls back every change,
// including the nested seed transactions. Run serially with other DB tests.
func TestImagePersistence(t *testing.T) {
	db := testutil.SeededDB(t)
	tx := db.Begin()
	require.NoError(t, tx.Error)
	defer tx.Rollback()

	const customProduct = "https://example.test/custom-product.jpg"
	const customBanner = "https://example.test/custom-banner.jpg"
	const placeholder = "https://placehold.co/600x338?text=old"
	const emberImage = "https://cdn.cloudflare.steamstatic.com/steam/apps/1172620/library_hero.jpg"
	const starforgeImage = "https://cdn.cloudflare.steamstatic.com/steam/apps/275850/library_hero.jpg"
	const giftBanner = "https://images.unsplash.com/photo-1629610306962-a8aa73153d0e?w=1600&h=533&fit=crop&auto=format&q=85"

	productImage := func(slug string) string {
		t.Helper()
		var image string
		require.NoError(t, tx.Raw("SELECT image_url FROM products WHERE slug = ?", slug).Row().Scan(&image))
		return image
	}
	bannerImage := func(link string) string {
		t.Helper()
		var image string
		require.NoError(t, tx.Raw(`SELECT i.banner_image_url FROM homepage_block_items i
            JOIN homepage_blocks b ON b.id = i.block_id
            WHERE b.key = 'hero_banners' AND i.banner_link = ?`, link).Row().Scan(&image))
		return image
	}
	setProduct := func(slug, image string) {
		t.Helper()
		result := tx.Exec("UPDATE products SET image_url = ? WHERE slug = ?", image, slug)
		require.NoError(t, result.Error)
		require.EqualValues(t, 1, result.RowsAffected)
	}
	setBanner := func(link, image string) {
		t.Helper()
		result := tx.Exec(`UPDATE homepage_block_items SET banner_image_url = ?
            WHERE block_id = (SELECT id FROM homepage_blocks WHERE key = 'hero_banners')
            AND banner_link = ?`, image, link)
		require.NoError(t, result.Error)
		require.EqualValues(t, 1, result.RowsAffected)
	}

	setProduct("ember-tides", customProduct)
	setProduct("starforge-odyssey", placeholder)
	setBanner("/products/ember-tides", customBanner)
	setBanner("/products/nimbus-store-gift-card-25", placeholder)

	// Exercise the data migration on an existing catalog, not just an empty DB.
	migration, err := migrations.FS.ReadFile("000006_catalog_images.up.sql")
	require.NoError(t, err)
	require.NoError(t, tx.Exec(string(migration)).Error)
	require.Equal(t, customProduct, productImage("ember-tides"))
	require.Equal(t, starforgeImage, productImage("starforge-odyssey"))
	require.Equal(t, customBanner, bannerImage("/products/ember-tides"))
	require.Equal(t, giftBanner, bannerImage("/products/nimbus-store-gift-card-25"))

	// A reordering must not duplicate a banner or reset its artwork.
	require.NoError(t, tx.Exec(`UPDATE homepage_block_items SET position = 99
        WHERE block_id = (SELECT id FROM homepage_blocks WHERE key = 'hero_banners')
        AND banner_link = '/products/ember-tides'`).Error)
	// Check repair during seed as well, independently of migration.
	setProduct("starforge-odyssey", placeholder)
	setBanner("/products/nimbus-store-gift-card-25", placeholder)
	var beforeID string
	require.NoError(t, tx.Raw("SELECT id::text FROM products WHERE slug = 'ember-tides'").Row().Scan(&beforeID))
	var beforeKeys int64
	require.NoError(t, tx.Raw("SELECT count(*) FROM digital_keys").Row().Scan(&beforeKeys))

	for n := 0; n < 2; n++ {
		require.NoError(t, seed.Run(context.Background(), tx, testutil.Cipher(t)))
		require.Equal(t, customProduct, productImage("ember-tides"))
		require.Equal(t, starforgeImage, productImage("starforge-odyssey"))
		require.Equal(t, customBanner, bannerImage("/products/ember-tides"))
		require.Equal(t, giftBanner, bannerImage("/products/nimbus-store-gift-card-25"))
	}
	var count, position int
	require.NoError(t, tx.Raw(`SELECT count(*), max(position) FROM homepage_block_items
        WHERE block_id = (SELECT id FROM homepage_blocks WHERE key = 'hero_banners')
        AND banner_link = '/products/ember-tides'`).Row().Scan(&count, &position))
	require.Equal(t, 1, count)
	require.Equal(t, 99, position)
	var afterID string
	require.NoError(t, tx.Raw("SELECT id::text FROM products WHERE slug = 'ember-tides'").Row().Scan(&afterID))
	require.Equal(t, beforeID, afterID)
	var afterKeys int64
	require.NoError(t, tx.Raw("SELECT count(*) FROM digital_keys").Row().Scan(&afterKeys))
	require.Equal(t, beforeKeys, afterKeys)

	// Empty images should be repaired too, with no change to identity.
	setProduct("ember-tides", "")
	require.NoError(t, seed.Run(context.Background(), tx, testutil.Cipher(t)))
	require.Equal(t, emberImage, productImage("ember-tides"))
}
