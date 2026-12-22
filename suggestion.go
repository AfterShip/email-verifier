package emailverifier

import (
	"maps"
	"slices"
	"strings"

	"github.com/hbollon/go-edlib"
	"golang.org/x/net/publicsuffix"
)

// SuggestDomain checks if domain has a typo and suggests a similar correct domain from metadata,
// returns a suggestion
func (v *Verifier) SuggestDomain(domain string) string {
	if domain == "" {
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
	closestDomain = domain

	closestSecondLevelDomain := findClosestDomain(sld, sortedKeys(suggestionSecondLevelDomains), secondLevelThreshold)
	closestTopLevelDomain := ""
	// A top-level domain on the public suffix list is real, whether or not
	// the list above names it (yahoo.cl, adres.gov.co): only a suffix that
	// does not exist is a typo.
	if _, icann := publicsuffix.PublicSuffix(domain); !icann {
		closestTopLevelDomain = findClosestDomain(tld, sortedKeys(suggestionTopLevelDomains), topLevelThreshold)
	}

	if closestSecondLevelDomain != "" && closestSecondLevelDomain != sld {
		localTypo = true
		closestDomain = strings.ReplaceAll(closestDomain, sld, closestSecondLevelDomain)

	}
	if closestTopLevelDomain != "" && closestTopLevelDomain != tld && sld != "" {
		localTypo = true
		closestDomain = strings.ReplaceAll(closestDomain, tld, closestTopLevelDomain)
	}

	if localTypo {
		return closestDomain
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
