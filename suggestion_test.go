package emailverifier

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSuggestDomainOK_HitExactDomain(t *testing.T) {
	domain := "gmail.com"

	ret := verifier.SuggestDomain(domain)
	assert.Empty(t, ret)
}

func TestSuggestDomainOK_NullString(t *testing.T) {
	domain := ""

	ret := verifier.SuggestDomain(domain)
	assert.Empty(t, ret)
}

func TestSuggestDomainOK_SimilarDomain1(t *testing.T) {
	domain := "gmaii.com"

	ret := verifier.SuggestDomain(domain)
	assert.Equal(t, "gmail.com", ret)
}

func TestSuggestDomainOK_SimilarDomain2(t *testing.T) {
	domain := "gmai.com"

	ret := verifier.SuggestDomain(domain)
	assert.Equal(t, "gmail.com", ret)
}

func TestSuggestDomainOK_TLD(t *testing.T) {
	domain := "gmail.edd"

	ret := verifier.SuggestDomain(domain)
	assert.Equal(t, "gmail.edu", ret)
}

func TestSuggestDomainOK_SLD(t *testing.T) {
	domain := "homail.aftership"

	ret := verifier.SuggestDomain(domain)
	assert.Equal(t, "hotmail.aftership", ret)
}

func TestSuggestDomainOK_TLDInsideSLD(t *testing.T) {
	domain := "conference.con"

	ret := verifier.SuggestDomain(domain)
	assert.Equal(t, "conference.com", ret)
}

func TestSuggestDomainOK_Transposition(t *testing.T) {
	// Two swapped letters are one edit, so these come closest to gmail.com
	// and not to a smaller provider one substitution away (tamil.com).
	for _, domain := range []string{"gamil.com", "gmial.com", "gmaill.com"} {
		assert.Equal(t, "gmail.com", verifier.SuggestDomain(domain), domain)
	}
}

func TestSuggestDomainOK_Deterministic(t *testing.T) {
	for range 50 {
		assert.Equal(t, "gmail.com", verifier.SuggestDomain("gamil.com"))
	}
}

func TestSuggestDomainOK_KnownFreeProvider(t *testing.T) {
	for _, domain := range []string{"foxmail.com", "qmail.com", "mail.co.za", "protonmail.com"} {
		assert.Empty(t, verifier.SuggestDomain(domain), domain)
	}
}

func TestSuggestDomainOK_NotAnotherSmallProvider(t *testing.T) {
	// Each of these is closer to some provider on the free list than the
	// threshold, but none is a typo of a common one.
	for _, domain := range []string{"fmail.com", "yopmail.com", "cool.com", "uo.com", "banlamail.com", "gmail.co.za"} {
		ret := verifier.SuggestDomain(domain)
		assert.NotContains(t, []string{"nfmail.com", "popmail.com", "chol.com", "go.com", "lankamail.com", "mail.co.za"}, ret, domain)
	}
}

func TestSuggestDomainOK_RealCountryCodeTLD(t *testing.T) {
	for _, domain := range []string{"yahoo.cl", "adres.gov.co", "dbu.edu.et", "gmail.co.za"} {
		assert.Empty(t, verifier.SuggestDomain(domain), domain)
	}
}

func TestSuggestDomainOK_MistypedProviderTLD(t *testing.T) {
	for domain, want := range map[string]string{
		"gmail.co":   "gmail.com",
		"gmail.con":  "gmail.com",
		"outlook.cm": "outlook.com",
		"icloud.co":  "icloud.com",
	} {
		assert.Equal(t, want, verifier.SuggestDomain(domain), domain)
	}
}

func TestSuggestDomainOK_PrivateSuffixTLD(t *testing.T) {
	// pages.dev is a private suffix, so PublicSuffix reports icann false,
	// but .dev is real and must not become .de.
	for _, domain := range []string{"x.pages.dev", "foo.github.io"} {
		assert.Empty(t, verifier.SuggestDomain(domain), domain)
	}
}

func TestSuggestionDomainsAreFree(t *testing.T) {
	for _, domain := range suggestionDomains {
		assert.True(t, freeDomains[domain], domain)
	}
}

// domainOfLength builds a domain exactly n octets long that ends in the
// mistyped TLD "con", from labels no longer than DNS allows.
func domainOfLength(n int) string {
	label := strings.Repeat("a", 63)
	last := n - 3*(len(label)+1) - len(".con")
	return label + "." + label + "." + label + "." + strings.Repeat("b", last) + ".con"
}

func TestSuggestDomain_LengthLimit(t *testing.T) {
	longest := domainOfLength(maxDomainLength)
	if len(longest) != 253 {
		t.Fatalf("test domain is %d octets, want 253", len(longest))
	}
	assert.Equal(t, strings.TrimSuffix(longest, ".con")+".com", verifier.SuggestDomain(longest))
	assert.Empty(t, verifier.SuggestDomain(domainOfLength(maxDomainLength+1)))
}
