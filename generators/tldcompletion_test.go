package generators

import (
	"slices"
	"strings"
	"testing"
)

// isValidDomain reports whether domain has at least two labels of 1-63
// letters, digits or inner hyphens, ending in an alphabetic TLD of at least
// two letters.
func isValidDomain(domain string) bool {
	if len(domain) == 0 || len(domain) > 253 {
		return false
	}

	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}

	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		if strings.Trim(label, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-") != "" {
			return false
		}
	}

	tld := labels[len(labels)-1]
	return len(tld) >= 2 && strings.Trim(tld, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}

func TestTLDCompletionSkipsInvalidSplits(t *testing.T) {
	cases := []struct {
		domain   string
		contains string // substring a split must produce, if any
		excludes string // substring no split may produce, if any
	}{
		{"examplenet.com", "example.net", ""}, // name ends with a TLD
		{"chamsys.co.uk", "", "chamsys..co"},  // no empty label
		{"trellis-co.com", "", "trellis-.co"}, // no trailing hyphen
		{"net.com", "", ".net"},               // no empty first label
		{"gov.uk", "", ".gov"},                // no empty first label
	}

	for _, tc := range cases {
		t.Run(tc.domain, func(t *testing.T) {
			kind, got := tldCompletion(tc.domain)
			if kind != "complete-with-tld" {
				t.Fatalf("tldCompletion(%q) kind = %q, want %q", tc.domain, kind, "complete-with-tld")
			}

			for _, variant := range got {
				if !isValidDomain(variant) {
					t.Errorf("tldCompletion(%q) produced invalid domain %q", tc.domain, variant)
				}
				if tc.excludes != "" && strings.Contains(variant, tc.excludes) {
					t.Errorf("tldCompletion(%q) produced %q, want nothing containing %q", tc.domain, variant, tc.excludes)
				}
			}

			if tc.contains != "" {
				found := slices.ContainsFunc(got, func(v string) bool {
					return strings.Contains(v, tc.contains)
				})
				if !found {
					t.Errorf("tldCompletion(%q) = %v, want an output containing %q", tc.domain, got, tc.contains)
				}
			}
		})
	}
}
