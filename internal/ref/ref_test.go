package ref

import (
	"testing"
	"time"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Fix the login bug", "fix-the-login-bug"},
		{"Fix bug #123 & re-test!!!", "fix-bug-123-re-test"},
		{"Hello World", "hello-world"},
		{"  spaces  everywhere  ", "spaces-everywhere"},
		{"UPPERCASE", "uppercase"},
		{"already-slugified", "already-slugified"},
		{"special@#$%chars", "special-chars"},
		{"multiple   spaces", "multiple-spaces"},
		{"", ""},
		{"123 numeric start", "123-numeric-start"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Slugify(tt.input)
			if result != tt.expected {
				t.Errorf("Slugify(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	date := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		summary  string
		expected string
	}{
		{"Fix the thing", "2026-03-24-fix-the-thing"},
		{"Deploy to prod", "2026-03-24-deploy-to-prod"},
		{"Fix bug #123 & re-test!!!", "2026-03-24-fix-bug-123-re-test"},
	}

	for _, tt := range tests {
		t.Run(tt.summary, func(t *testing.T) {
			result := Generate(tt.summary, date)
			if result != tt.expected {
				t.Errorf("Generate(%q) = %q, want %q", tt.summary, result, tt.expected)
			}
		})
	}
}

func TestWithSuffix(t *testing.T) {
	tests := []struct {
		base     string
		n        int
		expected string
	}{
		{"2026-03-24-fix-the-thing", 1, "2026-03-24-fix-the-thing"},
		{"2026-03-24-fix-the-thing", 2, "2026-03-24-fix-the-thing-2"},
		{"2026-03-24-fix-the-thing", 3, "2026-03-24-fix-the-thing-3"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := WithSuffix(tt.base, tt.n)
			if result != tt.expected {
				t.Errorf("WithSuffix(%q, %d) = %q, want %q", tt.base, tt.n, result, tt.expected)
			}
		})
	}
}
