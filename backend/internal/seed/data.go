package seed

// All sellers, products and banners below are fictional demo data.

type platformSpec struct {
	Code string
	Name string
}

type regionSpec struct {
	Code string
	Name string
}

type sellerSpec struct {
	Name      string
	RatingBP  int
	KeyPrefix string
}

type productSpec struct {
	Slug        string
	Name        string
	Kind        string
	Platform    string // empty for platform-agnostic products (gift cards, subscriptions)
	Region      string
	MSRPCents   int64
	Popularity  int
	Description string
}

type bannerSpec struct {
	Title string
	Link  string
}

type blockSpec struct {
	Key      string
	Type     string
	Title    string
	Position int
	Rule     string
	Limit    int
	Banners  []bannerSpec
	Curated  []string
}

var platformSpecs = []platformSpec{
	{Code: "pc", Name: "PC"},
	{Code: "ps5", Name: "PlayStation 5"},
	{Code: "xbox", Name: "Xbox Series X|S"},
}

var regionSpecs = []regionSpec{
	{Code: "global", Name: "Global"},
	{Code: "eu", Name: "Europe"},
	{Code: "us", Name: "United States"},
}

var sellerSpecs = []sellerSpec{
	{Name: "Nordic Keys", RatingBP: 9720, KeyPrefix: "NORD"},
	{Name: "PixelVault", RatingBP: 9480, KeyPrefix: "PXVL"},
	{Name: "Ardent Codes", RatingBP: 9610, KeyPrefix: "ARDT"},
	{Name: "LumaStore", RatingBP: 9250, KeyPrefix: "LUMA"},
	{Name: "Brightkey Market", RatingBP: 8930, KeyPrefix: "BRKY"},
}

// soldOutSlug has offers but no available keys, so it must show in_stock=false.
const soldOutSlug = "summit-breakers"

var productSpecs = []productSpec{
	{Slug: "ember-tides", Name: "Ember Tides", Kind: "game", Platform: "pc", Region: "global", MSRPCents: 3999, Popularity: 95, Description: "Sail a burning archipelago and trade relics before the tide rises."},
	{Slug: "starforge-odyssey", Name: "Starforge Odyssey", Kind: "game", Platform: "ps5", Region: "eu", MSRPCents: 5999, Popularity: 90, Description: "Command a fleet of forges across a fractured star cluster."},
	{Slug: "crimson-hollow", Name: "Crimson Hollow", Kind: "game", Platform: "xbox", Region: "us", MSRPCents: 4999, Popularity: 88, Description: "A gothic action-platformer set beneath a city that never sleeps."},
	{Slug: "eldoria-quest", Name: "Eldoria Quest", Kind: "game", Platform: "pc", Region: "global", MSRPCents: 3499, Popularity: 85, Description: "A sprawling fantasy RPG with hand-drawn kingdoms and branching quests."},
	{Slug: "neon-drift-zero", Name: "Neon Drift Zero", Kind: "game", Platform: "pc", Region: "global", MSRPCents: 2499, Popularity: 80, Description: "Neon-soaked hover racing with a soundtrack that hits harder than the crashes."},
	{Slug: soldOutSlug, Name: "Summit Breakers", Kind: "game", Platform: "ps5", Region: "eu", MSRPCents: 3999, Popularity: 70, Description: "Co-op climbing chaos for up to four players on icy peaks."},
	{Slug: "iron-harbor-tactics", Name: "Iron Harbor Tactics", Kind: "game", Platform: "pc", Region: "us", MSRPCents: 2999, Popularity: 60, Description: "Turn-based harbour defence with a deep upgrade tree."},
	{Slug: "pixel-rally-legends", Name: "Pixel Rally Legends", Kind: "game", Platform: "xbox", Region: "global", MSRPCents: 1999, Popularity: 75, Description: "Retro rally racing with pixel-perfect drifting and ghost replays."},
	{Slug: "shadow-cartograph", Name: "Shadow Cartograph", Kind: "game", Platform: "pc", Region: "eu", MSRPCents: 4499, Popularity: 65, Description: "Map unknown realms by lantern light in this atmospheric exploration game."},
	{Slug: "glacier-frontier", Name: "Glacier Frontier", Kind: "game", Platform: "ps5", Region: "us", MSRPCents: 5499, Popularity: 72, Description: "Survive a frozen wilderness, build outposts and trade with wandering caravans."},
	{Slug: "lantern-keepers", Name: "Lantern Keepers", Kind: "game", Platform: "pc", Region: "global", MSRPCents: 1499, Popularity: 58, Description: "Cooperative puzzle adventure about keeping the night's lanterns burning."},
	{Slug: "voidline-racer", Name: "Voidline Racer", Kind: "game", Platform: "xbox", Region: "eu", MSRPCents: 3299, Popularity: 62, Description: "High-speed zero-gravity racing through abandoned station rings."},
	{Slug: "cobalt-skies", Name: "Cobalt Skies", Kind: "game", Platform: "ps5", Region: "global", MSRPCents: 2799, Popularity: 55, Description: "Pilot a patchwork airship across floating islands and storm fronts."},
	{Slug: "mosswood-chronicles", Name: "Mosswood Chronicles", Kind: "game", Platform: "pc", Region: "us", MSRPCents: 1899, Popularity: 50, Description: "A cosy story-driven adventure through a forest that remembers everything."},
	{Slug: "rune-circuit", Name: "Rune Circuit", Kind: "game", Platform: "xbox", Region: "us", MSRPCents: 2199, Popularity: 48, Description: "Arcade pinball meets runic combat in a single shimmering arena."},
	{Slug: "dustline-arena", Name: "Dustline Arena", Kind: "game", Platform: "ps5", Region: "eu", MSRPCents: 1999, Popularity: 45, Description: "Fast-paced desert arena shooter with destructible cover."},
	{Slug: "harbor-of-echoes", Name: "Harbor of Echoes", Kind: "game", Platform: "pc", Region: "eu", MSRPCents: 1599, Popularity: 40, Description: "Narrative mystery set in a harbour town where sounds linger for years."},
	{Slug: "quasar-smash", Name: "Quasar Smash", Kind: "game", Platform: "xbox", Region: "global", MSRPCents: 1299, Popularity: 38, Description: "Brick-breaker with orbital physics and boss-sized paddles."},
	{Slug: "orbit-garden", Name: "Orbit Garden", Kind: "game", Platform: "pc", Region: "global", MSRPCents: 999, Popularity: 35, Description: "Grow plants on tiny moons and tend them through the seasons."},
	{Slug: "skyline-cricket-26", Name: "Skyline Cricket 26", Kind: "game", Platform: "ps5", Region: "eu", MSRPCents: 4999, Popularity: 68, Description: "Fictional sports sim with upgraded fielding and a rebuilt career mode."},
	{Slug: "cosmic-puzzle-deluxe", Name: "Cosmic Puzzle Deluxe", Kind: "game", Platform: "pc", Region: "global", MSRPCents: 699, Popularity: 30, Description: "A relaxing collection of constellation-themed puzzles."},
	{Slug: "nimbus-store-gift-card-25", Name: "Nimbus Store Gift Card 25", Kind: "gift_card", Region: "global", MSRPCents: 2500, Popularity: 92, Description: "Store credit for the fictional Nimbus digital store. Code delivered after checkout."},
	{Slug: "nimbus-store-gift-card-50", Name: "Nimbus Store Gift Card 50", Kind: "gift_card", Region: "global", MSRPCents: 5000, Popularity: 89, Description: "Larger store credit for the fictional Nimbus digital store."},
	{Slug: "pixelmart-gift-card-20", Name: "PixelMart Gift Card 20", Kind: "gift_card", Region: "eu", MSRPCents: 2000, Popularity: 66, Description: "Fictional PixelMart credit redeemable across the European storefront."},
	{Slug: "lumen-gift-card-10", Name: "Lumen Gift Card 10", Kind: "gift_card", Region: "us", MSRPCents: 1000, Popularity: 42, Description: "Fictional Lumen credit for the US storefront."},
	{Slug: "nimbus-plus-1-month", Name: "Nimbus Plus 1 Month", Kind: "subscription", Region: "global", MSRPCents: 1199, Popularity: 77, Description: "One month of fictional Nimbus Plus perks and member pricing."},
	{Slug: "nimbus-plus-12-months", Name: "Nimbus Plus 12 Months", Kind: "subscription", Region: "global", MSRPCents: 9999, Popularity: 59, Description: "Twelve months of fictional Nimbus Plus perks and member pricing."},
	{Slug: "arcade-pass-3-months", Name: "Arcade Pass 3 Months", Kind: "subscription", Region: "eu", MSRPCents: 2999, Popularity: 52, Description: "Three months of a fictional arcade game library for European accounts."},
}

var homeBlockSpecs = []blockSpec{
	{
		Key: "hero_banners", Type: "banner", Title: "Featured", Position: 1,
		Banners: []bannerSpec{
			{Title: "Ember Tides is here", Link: "/products/ember-tides"},
			{Title: "Gift cards for every store", Link: "/products/nimbus-store-gift-card-25"},
			{Title: "Plus perks, all year", Link: "/products/nimbus-plus-12-months"},
		},
	},
	{Key: "best_sellers", Type: "product_row", Title: "Best sellers", Position: 2, Rule: "popularity", Limit: 6},
	{Key: "deals", Type: "product_row", Title: "Deals of the day", Position: 3, Rule: "discount", Limit: 6},
	{Key: "editors_picks", Type: "product_row", Title: "Editor's picks", Position: 4, Rule: "curated", Limit: 4,
		Curated: []string{"ember-tides", "starforge-odyssey", "lantern-keepers", "nimbus-plus-1-month"}},
}
