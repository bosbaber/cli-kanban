package ref

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

// Generate creates a reference slug from a summary and date.
// Format: YYYY-MM-DD-slugified-summary
func Generate(summary string, date time.Time) string {
	slug := Slugify(summary)
	prefix := date.Format("2006-01-02")
	return prefix + "-" + slug
}

// Slugify converts a string to a URL-friendly slug.
// Drops all non-alphanumeric characters, lowercases, replaces spaces/runs with hyphens.
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = nonAlphanumeric.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// WithSuffix appends a collision suffix to a reference.
func WithSuffix(base string, n int) string {
	if n <= 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, n)
}
