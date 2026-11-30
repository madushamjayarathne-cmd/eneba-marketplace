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

func TestPlaceholderURL(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		w, h  int
		want  string
		query string
	}{
		{name: "spaces become plus signs", text: "Summit Breakers", w: 600, h: 338, want: "https://placehold.co/600x338?text=Summit+Breakers", query: "Summit Breakers"},
		{name: "ampersand is escaped", text: "A&B", w: 1200, h: 400, want: "https://placehold.co/1200x400?text=A%26B", query: "A&B"},
		{name: "unicode is percent-encoded", text: "Café", w: 10, h: 10, want: "https://placehold.co/10x10?text=Caf%C3%A9", query: "Café"},
		{name: "empty text still yields a valid URL", text: "", w: 1, h: 1, want: "https://placehold.co/1x1?text="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := placeholderURL(tc.text, tc.w, tc.h)
			assert.Equal(t, tc.want, got)
			if tc.query != "" {
				parsed, err := url.Parse(got)
				require.NoError(t, err)
				assert.Equal(t, tc.query, parsed.Query().Get("text"), "query must round-trip")
			}
		})
	}

	for _, p := range productSpecs {
		got := placeholderURL(p.Name, 600, 338)
		assert.True(t, strings.HasPrefix(got, "https://placehold.co/600x338?text="), got)
		assert.Equal(t, got, placeholderURL(p.Name, 600, 338), "repeated calls must return the same URL")
	}
}
