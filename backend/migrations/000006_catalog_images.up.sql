-- Repair previously seeded image URLs without replacing customized images.
-- On an empty database this is a no-op; the updated seeder inserts the defaults.
-- Restores the previous visual-test URL mapping; review third-party artwork rights before public use.
WITH product_images(slug, image_url) AS (
    VALUES
        ('ember-tides', 'https://cdn.cloudflare.steamstatic.com/steam/apps/1172620/library_hero.jpg'),
        ('starforge-odyssey', 'https://cdn.cloudflare.steamstatic.com/steam/apps/275850/library_hero.jpg'),
        ('crimson-hollow', 'https://cdn.cloudflare.steamstatic.com/steam/apps/367520/library_hero.jpg'),
        ('eldoria-quest', 'https://cdn.cloudflare.steamstatic.com/steam/apps/1245620/library_hero.jpg'),
        ('neon-drift-zero', 'https://cdn.cloudflare.steamstatic.com/steam/apps/396900/library_hero.jpg'),
        ('summit-breakers', 'https://cdn.cloudflare.steamstatic.com/steam/apps/1055540/library_hero.jpg'),
        ('iron-harbor-tactics', 'https://cdn.cloudflare.steamstatic.com/steam/apps/268500/library_hero.jpg'),
        ('pixel-rally-legends', 'https://cdn.cloudflare.steamstatic.com/steam/apps/550320/library_hero.jpg'),
        ('shadow-cartograph', 'https://cdn.cloudflare.steamstatic.com/steam/apps/383870/library_hero.jpg'),
        ('glacier-frontier', 'https://cdn.cloudflare.steamstatic.com/steam/apps/305620/library_hero.jpg'),
        ('lantern-keepers', 'https://cdn.cloudflare.steamstatic.com/steam/apps/638230/library_hero.jpg'),
        ('voidline-racer', 'https://cdn.cloudflare.steamstatic.com/steam/apps/228380/library_hero.jpg'),
        ('cobalt-skies', 'https://cdn.cloudflare.steamstatic.com/steam/apps/252490/library_hero.jpg'),
        ('mosswood-chronicles', 'https://cdn.cloudflare.steamstatic.com/steam/apps/242760/library_hero.jpg'),
        ('rune-circuit', 'https://cdn.cloudflare.steamstatic.com/steam/apps/442120/library_hero.jpg'),
        ('dustline-arena', 'https://cdn.cloudflare.steamstatic.com/steam/apps/1172470/library_hero.jpg'),
        ('harbor-of-echoes', 'https://cdn.cloudflare.steamstatic.com/steam/apps/1562430/library_hero.jpg'),
        ('quasar-smash', 'https://cdn.cloudflare.steamstatic.com/steam/apps/212680/library_hero.jpg'),
        ('orbit-garden', 'https://cdn.cloudflare.steamstatic.com/steam/apps/413150/library_hero.jpg'),
        ('skyline-cricket-26', 'https://cdn.cloudflare.steamstatic.com/steam/apps/2358260/library_hero.jpg'),
        ('cosmic-puzzle-deluxe', 'https://cdn.cloudflare.steamstatic.com/steam/apps/257510/library_hero.jpg'),
        ('nimbus-store-gift-card-25', 'https://images.pexels.com/photos/4284285/pexels-photo-4284285.jpeg?auto=compress&cs=tinysrgb&w=600'),
        ('nimbus-store-gift-card-50', 'https://images.pexels.com/photos/4284284/pexels-photo-4284284.jpeg?auto=compress&cs=tinysrgb&w=600'),
        ('pixelmart-gift-card-20', 'https://images.pexels.com/photos/34972174/pexels-photo-34972174.jpeg?auto=compress&cs=tinysrgb&w=600'),
        ('lumen-gift-card-10', 'https://images.pexels.com/photos/6057135/pexels-photo-6057135.jpeg?auto=compress&cs=tinysrgb&w=600'),
        ('nimbus-plus-1-month', 'https://images.pexels.com/photos/12380741/pexels-photo-12380741.jpeg?auto=compress&cs=tinysrgb&w=600'),
        ('nimbus-plus-12-months', 'https://images.pexels.com/photos/7774029/pexels-photo-7774029.jpeg?auto=compress&cs=tinysrgb&w=600'),
        ('arcade-pass-3-months', 'https://images.pexels.com/photos/29702644/pexels-photo-29702644.jpeg?auto=compress&cs=tinysrgb&w=600')
), updated_products AS (
    UPDATE products p
    SET image_url = v.image_url
    FROM product_images v
    WHERE p.slug = v.slug
      AND (p.image_url IS NULL OR btrim(p.image_url) = ''
           OR p.image_url LIKE 'https://placehold.co/%')
    RETURNING p.id
), banner_images(banner_link, image_url) AS (
    VALUES
        ('/products/ember-tides', 'https://cdn.cloudflare.steamstatic.com/steam/apps/1172620/library_hero.jpg'),
        ('/products/nimbus-store-gift-card-25', 'https://images.unsplash.com/photo-1629610306962-a8aa73153d0e?w=1600&h=533&fit=crop&auto=format&q=85'),
        ('/products/nimbus-plus-12-months', 'https://images.unsplash.com/photo-1612287230202-1ff1d85d1bdf?w=1600&h=533&fit=crop&auto=format&q=85')
)
UPDATE homepage_block_items i
SET banner_image_url = v.image_url
FROM homepage_blocks b, banner_images v
WHERE b.id = i.block_id AND b.key = 'hero_banners' AND b.type = 'banner'
  AND i.banner_link = v.banner_link AND i.product_id IS NULL
  AND (i.banner_image_url IS NULL OR btrim(i.banner_image_url) = ''
       OR i.banner_image_url LIKE 'https://placehold.co/%');
