package emailverifier

import (
	"maps"
	"slices"
	"strings"

	"github.com/hbollon/go-edlib"
	"golang.org/x/net/publicsuffix"
)

// maxDomainLength is the longest domain name DNS can carry, in octets: RFC 1035
// allows 255 on the wire, which is 253 written out with dots.
const maxDomainLength = 253

// SuggestDomain checks if domain has a typo and suggests a similar correct domain from metadata,
// returns a suggestion
func (v *Verifier) SuggestDomain(domain string) string {
	// The comparisons below cost time in proportion to the input, so it is
	// bounded first by the DNS limit, counted on the input as given, as
	// python-email-validator does. For an ASCII name that is exact; a Unicode
	// name is measured before conversion, so this is a bound, not a verdict.
	if domain == "" || len(domain) > maxDomainLength {
		return ""
	}

	domain = strings.ToLower(domain)
	// A known free provider is not a typo of another one, however close the
	// two are spelled.
	if freeDomains[domain] {
		return ""
	}

	sld, tld := splitDomain(domain)
	// If the domain is a valid second level domain and top level domain, do not suggest anything
	if sld != "" && tld != "" {
		if suggestionSecondLevelDomains[sld] && suggestionTopLevelDomains[tld] {
			return ""
		}

	}

	closestDomain := findClosestDomain(domain, suggestionDomains, domainThreshold)
	if closestDomain != "" {
		if closestDomain == domain {
			// The domain exactly matches one of the suggestion domains, no suggestion provided.
			return ""
		}
		// The domain closely matches one of the suggestion domains
		return closestDomain
	}

	var localTypo bool
	parts := strings.Split(domain, ".")
	n := len(parts)

	closestSecondLevelDomain := findClosestDomain(sld, sortedKeys(suggestionSecondLevelDomains), secondLevelThreshold)
	closestTopLevelDomain := ""
	// A top-level domain on the public suffix list is real, whether or not
	// the list above names it (yahoo.cl, adres.gov.co): only a suffix that
	// does not exist is a typo. PublicSuffix falls back to the last label,
	// with icann false, only when no rule lists the suffix; a private suffix
	// such as pages.dev is also icann false, but sits under a real TLD.
	if ps, icann := publicsuffix.PublicSuffix(domain); !icann && ps == tld {
		closestTopLevelDomain = findClosestDomain(tld, sortedKeys(suggestionTopLevelDomains), topLevelThreshold)
	}

	if closestSecondLevelDomain != "" && closestSecondLevelDomain != sld {
		localTypo = true
		parts[n-2] = closestSecondLevelDomain
	}
	if closestTopLevelDomain != "" && closestTopLevelDomain != tld && sld != "" {
		localTypo = true
		parts[n-1] = closestTopLevelDomain
	}

	if localTypo {
		return strings.Join(parts, ".")
	}

	return ""
}

// findClosestDomain finds the candidate most similar to domain by optimal
// string alignment distance, which counts swapping two neighbouring letters
// (gamil, gmial) as one edit. Ties go to the earlier candidate.
func findClosestDomain(domain string, candidates []string, threshold float32) string {
	var maxDist = float32(-1)
	var closestDomain string

	if domain == "" || len(candidates) == 0 {
		return closestDomain
	}

	for _, d := range candidates {
		if domain == d {
			return domain
		}

		dist, _ := edlib.StringsSimilarity(domain, d, edlib.OSADamerauLevenshtein)
		if dist > maxDist {
			maxDist = dist
			closestDomain = d
		}
	}

	if maxDist >= threshold && closestDomain != "" {
		return closestDomain
	}

	return ""
}

func sortedKeys(m map[string]bool) []string {
	return slices.Sorted(maps.Keys(m))
}
