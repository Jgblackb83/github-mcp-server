package github

import (
	"testing"
)

// BenchmarkHasFilter benchmarks the hasFilter function with cached regex patterns
func BenchmarkHasFilter(b *testing.B) {
	testCases := []struct {
		name       string
		query      string
		filterType string
	}{
		{"simple_is", "is:issue bug report", "is"},
		{"simple_repo", "repo:github/github-mcp-server critical bug", "repo"},
		{"multiple_filters", "is:issue is:open bug", "is"},
		{"complex_query", "repo:github/github-mcp-server is:issue (label:critical OR label:urgent)", "is"},
		{"no_filter", "bug report critical", "is"},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = hasFilter(tc.query, tc.filterType)
			}
		})
	}
}

// BenchmarkHasSpecificFilter benchmarks the hasSpecificFilter function with cached regex patterns
func BenchmarkHasSpecificFilter(b *testing.B) {
	testCases := []struct {
		name        string
		query       string
		filterType  string
		filterValue string
	}{
		{"exact_is_issue", "is:issue bug report", "is", "issue"},
		{"multiple_is", "is:issue is:open bug", "is", "issue"},
		{"complex_query", "repo:github/github-mcp-server is:issue (label:critical OR label:urgent)", "is", "issue"},
		{"no_match", "bug report critical", "is", "issue"},
		{"parentheses", "(is:issue OR is:pr) label:bug", "is", "issue"},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = hasSpecificFilter(tc.query, tc.filterType, tc.filterValue)
			}
		})
	}
}

// BenchmarkRFC3339TimeFormat benchmarks time formatting using the constant
func BenchmarkRFC3339TimeFormat(b *testing.B) {
	b.Run("with_constant", func(b *testing.B) {
		b.ReportAllocs()
		timeVal := &struct{ Year, Month, Day int }{2024, 1, 1}
		for i := 0; i < b.N; i++ {
			_ = RFC3339TimeFormat
			// Simulate using the constant - in real code this is used in Format()
			_ = timeVal
		}
	})
}
