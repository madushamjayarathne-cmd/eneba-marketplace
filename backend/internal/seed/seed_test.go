package seed

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyTargetBounds(t *testing.T) {
	cases := []struct {
		name string
		slug string
		pi   int
		j    int
		want int
	}{
		{name: "sold-out product holds no keys", slug: soldOutSlug, pi: 0, j: 0, want: 0},
		{name: "sold-out product ignores offer index", slug: soldOutSlug, pi: 7, j: 3, want: 0},
		{name: "first offer minimum is two", slug: "any", pi: 0, j: 0, want: 2},
		{name: "wraps back to two after the cycle", slug: "any", pi: 4, j: 0, want: 2},
		{name: "pi three reaches the largest target of five", slug: "any", pi: 3, j: 0, want: 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, keyTarget(tc.slug, tc.pi, tc.j))
		})
	}

	for pi, p := range productSpecs {
		for j := 0; j < 3; j++ {
			target := keyTarget(p.Slug, pi, j)
			if p.Slug == soldOutSlug {
				assert.Zero(t, target, p.Slug)
				continue
			}
			assert.GreaterOrEqual(t, target, 2, "%s offer %d", p.Slug, j)
			assert.LessOrEqual(t, target, 5, "%s offer %d", p.Slug, j)
		}
	}
}

func TestOfferPrice(t *testing.T) {
	cases := []struct {
		name   string
		msrp   int64
		factor int64
		want   int64
	}{
		{name: "rounds 3119 down to 3099 (example from doc)", msrp: 3999, factor: 78, want: 3099},
		{name: "exact hundred minus one cent", msrp: 100, factor: 100, want: 99},
		{name: "97 percent of 1999", msrp: 1999, factor: 97, want: 1899},
		{name: "zero msrp clamps to zero", msrp: 0, factor: 97, want: 0},
		{name: "tiny result clamps to zero", msrp: 50, factor: 100, want: 0},
		{name: "zero factor clamps to zero", msrp: 5000, factor: 0, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, offerPrice(tc.msrp, tc.factor))
		})
	}

	for _, p := range productSpecs {
		for _, factor := range priceFactors {
			price := offerPrice(p.MSRPCents, factor)
			require.GreaterOrEqual(t, price, int64(0), p.Slug)
			assert.LessOrEqual(t, price, p.MSRPCents, p.Slug)
			if price > 0 {
				assert.Equal(t, int64(99), price%100, "%s at factor %d should end in 99 cents", p.Slug, factor)
			}
		}
	}
}

func TestKeyPlainPrefix(t *testing.T) {
	cases := []struct {
		name         string
		slug         string
		sellerPrefix string
		want         string
	}{
		{name: "upper-cases slug and joins seller prefix", slug: "summit-breakers", sellerPrefix: "NORD", want: "FAKE-SUMMIT-BREAKERS-NORD"},
		{name: "already upper-case slug is unchanged", slug: "ABC", sellerPrefix: "LUMA", want: "FAKE-ABC-LUMA"},
		{name: "empty slug keeps separators", slug: "", sellerPrefix: "PXVL", want: "FAKE--PXVL"},
		{name: "empty seller prefix keeps separator", slug: "neon-drift-zero", sellerPrefix: "", want: "FAKE-NEON-DRIFT-ZERO-"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, keyPlainPrefix(tc.slug, tc.sellerPrefix))
		})
	}
}

func TestConfiguredImageURLs(t *testing.T) {
	assert.Len(t, productSpecs, 28)
	seen := map[string]bool{}
	for _, p := range productSpecs {
		assert.False(t, seen[p.Slug], "duplicate product slug: %s", p.Slug)
		seen[p.Slug] = true
		assertImageURL(t, p.Slug, p.ImageURL)
	}
	count := 0
	for _, b := range homeBlockSpecs {
		for _, banner := range b.Banners {
			count++
			assertImageURL(t, banner.Link, banner.ImageURL)
			assert.True(t, seen[strings.TrimPrefix(banner.Link, "/products/")], banner.Link)
		}
	}
	assert.Equal(t, 3, count)
}

func assertImageURL(t *testing.T, name, raw string) {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err, name)
	assert.Equal(t, "https", u.Scheme, name)
	assert.NotEmpty(t, u.Host, name)
	assert.NotEqual(t, "placehold.co", u.Hostname(), name)
}
