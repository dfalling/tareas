package todos

import (
	"slices"
	"testing"
)

func notesPtr(s string) *string { return &s }

func TestExtractLinks(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		title string
		notes *string
		want  []string
	}{
		{
			name:  "no links",
			title: "buy milk",
			want:  []string{},
		},
		{
			name:  "link in title",
			title: "read https://example.com/post today",
			want:  []string{"https://example.com/post"},
		},
		{
			name:  "link in notes",
			title: "docs",
			notes: notesPtr("see https://docs.example.com/guide"),
			want:  []string{"https://docs.example.com/guide"},
		},
		{
			name:  "title links come before notes links",
			title: "https://a.example one https://b.example two",
			notes: notesPtr("https://c.example"),
			want:  []string{"https://a.example", "https://b.example", "https://c.example"},
		},
		{
			name:  "trailing sentence punctuation trimmed",
			title: "https://example.com/a, then b.",
			want:  []string{"https://example.com/a"},
		},
		{
			name:  "balanced parentheses kept",
			title: "https://en.wikipedia.org/wiki/Go_(programming_language)",
			want:  []string{"https://en.wikipedia.org/wiki/Go_(programming_language)"},
		},
		{
			name:  "unbalanced closing paren trimmed",
			title: "(see https://example.com/a)",
			want:  []string{"https://example.com/a"},
		},
		{
			name:  "uppercase scheme accepted",
			title: "HTTPS://EXAMPLE.COM/Page",
			want:  []string{"HTTPS://EXAMPLE.COM/Page"},
		},
		{
			name:  "scheme-only match dropped",
			title: "it is at https:// but goes nowhere",
			want:  []string{},
		},
		{
			name:  "other schemes ignored",
			title: "ftp://example.com/file and mailto:x@example.com",
			want:  []string{},
		},
		{
			name:  "markup delimiters end the match",
			title: "https://example.com/<b>bold</b>",
			want:  []string{"https://example.com/"},
		},
		{
			name:  "duplicates collapse",
			title: "https://example.com/a and again https://example.com/a",
			notes: notesPtr("https://example.com/a."),
			want:  []string{"https://example.com/a"},
		},
		{
			name:  "capped at three links",
			title: "https://a.example https://b.example https://c.example https://d.example",
			want:  []string{"https://a.example", "https://b.example", "https://c.example"},
		},
		{
			name:  "cap spills over from title to notes",
			title: "https://a.example https://b.example",
			notes: notesPtr("https://c.example https://d.example"),
			want:  []string{"https://a.example", "https://b.example", "https://c.example"},
		},
		{
			name:  "nil notes skipped",
			title: "no links here",
			notes: nil,
			want:  []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := ExtractLinks(tc.title, tc.notes)
			if !slices.Equal(got, tc.want) {
				t.Errorf("ExtractLinks(%q, notes) = %v, want %v", tc.title, got, tc.want)
			}
			if len(got) > MaxLinks {
				t.Errorf("ExtractLinks returned %d links, want at most %d", len(got), MaxLinks)
			}
		})
	}
}
