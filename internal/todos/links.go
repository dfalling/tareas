package todos

import (
	"net/url"
	"regexp"
	"strings"
)

// MaxLinks bounds how many links the UI surfaces per todo: titles and notes
// may mention more, but a row stays scannable with at most three.
const MaxLinks = 3

// linkPattern matches http(s) URLs in free text. The scan stops at
// whitespace and at the characters HTML escaping treats as markup (<, >,
// quotes); trailing prose punctuation is trimmed by trimLink.
var linkPattern = regexp.MustCompile(`(?i)https?://[^\s<>"']+`)

// linkTrail is punctuation prose tends to append right after a URL —
// sentence marks and quotes — which is almost never part of the address.
// ')' is handled separately, by balance, in trimLink.
const linkTrail = ".,;:!?…]\"'“”‘’"

// ExtractLinks returns up to MaxLinks unique http(s) URLs found in a todo's
// title and notes, in order of appearance with title links first. Matches
// that are not valid absolute URLs — "https://" with no host, say — are
// dropped, so the UI only renders links that open somewhere real.
func ExtractLinks(title string, notes *string) []string {
	out := make([]string, 0, MaxLinks)
	seen := make(map[string]bool, MaxLinks)

	// scan appends the new links found in one text field; it reports
	// whether the cap is reached and no further field needs scanning.
	scan := func(text string) bool {
		for _, raw := range linkPattern.FindAllString(text, -1) {
			link := trimLink(raw)
			if seen[link] || !validLink(link) {
				continue
			}
			seen[link] = true
			out = append(out, link)
			if len(out) == MaxLinks {
				return true
			}
		}
		return false
	}

	if scan(title) {
		return out
	}
	if notes != nil {
		scan(*notes)
	}
	return out
}

// trimLink strips trailing punctuation from a matched URL. Closing
// parentheses are removed only while unbalanced, so Wikipedia-style links
// like https://en.wikipedia.org/wiki/Go_(word) survive while a sentence's
// closing "(see https://example.com)" does not swallow a stray ')'.
func trimLink(s string) string {
	s = strings.TrimRight(s, linkTrail)
	for strings.HasSuffix(s, ")") && strings.Count(s, ")") > strings.Count(s, "(") {
		s = strings.TrimRight(s[:len(s)-1], linkTrail)
	}
	return s
}

// validLink reports whether s parses as an absolute http(s) URL with a
// host — the only kind rendered as a clickable link. Scheme comparisons
// are case-insensitive because the pattern accepts HTTPS:// as written.
func validLink(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")
}
