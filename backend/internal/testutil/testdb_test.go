package testutil

import "testing"

func TestValidateTestDatabaseURL(t *testing.T) {
	cases := []struct {
		raw   string
		valid bool
	}{
		{"postgres://localhost:5432/eneba_test", true},
		{"postgresql://localhost/eneba_test?sslmode=disable", true},
		{"postgres://localhost/eneba_marketplace", false},
		{"postgres://localhost/postgres", false},
		{"postgres://localhost/", false},
		{"", false},
		{"https://localhost/eneba_test", false},
	}
	for _, tc := range cases {
		if got := validateTestDatabaseURL(tc.raw) == nil; got != tc.valid {
			t.Errorf("unexpected validation result for test URL: got %t, want %t", got, tc.valid)
		}
	}
}
