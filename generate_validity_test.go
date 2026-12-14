package sqarol

import (
	"slices"
	"strings"
	"testing"

	"github.com/symbolsecurity/sqarol/generators"
)

// validityCorpus is the shared input set for the validity tests. Each entry
// targets one generation edge case.
var validityCorpus = []string{
	"example.com",         // normal
	"wawand.co",           // normal, short TLD
	"chamsys.co.uk",       // multi-level TLD
	"shop.example.com.au", // multi-level TLD
	"trellis-co.com",      // hyphens
	"a-b-c.com",           // hyphens, hyphen edges
	"examplenet.com",      // name ends with a TLD
	"net.com",             // name equals a TLD
	"gov.uk",              // name equals a TLD
	"x1.co",               // short name with digits
	"mail.google.com",     // subdomain
	"example.travel",      // long TLD
}

// isValidDomain reports whether domain is a well-formed domain name using
// rules independent from the fqdnPattern used by Generate: at least two
// labels of 1-63 letters, digits or inner hyphens, and an alphabetic TLD of
// at least two letters.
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

// TestGenerateReturnsOnlyValidDomains checks that every variant produced by
// Generate is a valid domain name.
func TestGenerateReturnsOnlyValidDomains(t *testing.T) {
	for _, domain := range validityCorpus {
		t.Run(domain, func(t *testing.T) {
			variants, err := Generate(domain)
			if err != nil {
				t.Fatalf("Generate(%q): %v", domain, err)
			}

			for _, v := range variants {
				if !isValidDomain(v.Variant) {
					t.Errorf("invalid variant %q from %q (kind %s)", v.Variant, domain, v.Kind)
				}
			}
		})
	}
}

// TestGenerateOnlyDropsInvalidVariants is a non-regression check: for every
// deterministic generator, Generate must return exactly the raw output minus
// the variants the independent validator rejects.
func TestGenerateOnlyDropsInvalidVariants(t *testing.T) {
	for _, domain := range validityCorpus {
		t.Run(domain, func(t *testing.T) {
			normalized, err := normalize(domain)
			if err != nil {
				t.Fatalf("normalize(%q): %v", domain, err)
			}

			generated, err := Generate(domain)
			if err != nil {
				t.Fatalf("Generate(%q): %v", domain, err)
			}

			got := make(map[string][]string)
			for _, v := range generated {
				got[v.Kind] = append(got[v.Kind], v.Variant)
			}

			for _, g := range generators.All {
				kind, raw := g(normalized)
				if kind == "extra-random-letter" {
					continue // random output cannot be reproduced
				}

				want := slices.DeleteFunc(slices.Clone(raw), func(v string) bool {
					return !isValidDomain(v)
				})

				if !equalMultiset(got[kind], want) {
					t.Errorf("kind %s: Generate returned %v, want %v", kind, got[kind], want)
				}
			}
		})
	}
}

// TestGenerateHyphenatedDomainHasNoHyphenEdges checks that Generate never
// returns a label starting or ending with a hyphen for a hyphenated input.
func TestGenerateHyphenatedDomainHasNoHyphenEdges(t *testing.T) {
	const domain = "a-b-c.com"

	variants, err := Generate(domain)
	if err != nil {
		t.Fatalf("Generate(%q): %v", domain, err)
	}

	kinds := make(map[string]bool)
	for _, v := range variants {
		kinds[v.Kind] = true

		for _, label := range strings.Split(v.Variant, ".") {
			if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
				t.Errorf("hyphen edge in label %q of variant %q (kind %s)", label, v.Variant, v.Kind)
			}
		}
	}

	for _, kind := range []string{"omission", "transposition"} {
		if !kinds[kind] {
			t.Errorf("kind %q produced no variants for %q", kind, domain)
		}
	}
}

// equalMultiset reports whether a and b hold the same values, ignoring order
// but not multiplicity.
func equalMultiset(a, b []string) bool {
	a = slices.Clone(a)
	b = slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
