package repository

import "testing"

func TestWriteupOrder(t *testing.T) {
	cases := []struct {
		sort string
		want string
	}{
		{"", "created_at DESC"},
		{"newest", "created_at DESC"},
		{"oldest", "created_at ASC"},
		{"hot", "like_count DESC, created_at DESC"},
		// Anything outside the whitelist must not reach ORDER BY.
		{"created_at; DROP TABLE writeups", "created_at DESC"},
		{"like_count DESC", "created_at DESC"},
		{"HOT", "created_at DESC"},
	}
	for _, tc := range cases {
		if got := writeupOrder(tc.sort); got != tc.want {
			t.Errorf("writeupOrder(%q) = %q, want %q", tc.sort, got, tc.want)
		}
	}
}
