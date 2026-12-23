package emailverifier

import (
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(emailRegexString)

// maxAddressLength is the longest address accepted, in octets. RFC 5321
// requires every server to accept a path of 256 octets, two of them the angle
// brackets, and RFC 3696 erratum 1690 concludes that a longer address is "not
// normally useful". Other validators apply the same cap; checking it before
// the regex also keeps an oversized input away from the checks that follow,
// whose cost grows with the input. The local part's 64 octets is not checked:
// RFC 5321 treats these sizes as limits to avoid rather than reject, and
// longer local parts are seen in practice.
const maxAddressLength = 254

// Syntax stores all information about an email Syntax
type Syntax struct {
	Username string `json:"username"`
	Domain   string `json:"domain"`
	Valid    bool   `json:"valid"`
}

// ParseAddress attempts to parse an email address and return it in the form of an Syntax
func (v *Verifier) ParseAddress(email string) Syntax {

	isAddressValid := IsAddressValid(email)
	if !isAddressValid {
		return Syntax{Valid: false}
	}

	index := strings.LastIndex(email, "@")
	username := email[:index]
	domain := strings.TrimSuffix(strings.ToLower(email[index+1:]), ".")

	return Syntax{
		Username: username,
		Domain:   domain,
		Valid:    isAddressValid,
	}
}

// IsAddressValid checks if email address is formatted correctly by using regex,
// and is no longer than maxAddressLength.
func IsAddressValid(email string) bool {
	if len(email) > maxAddressLength {
		return false
	}
	return emailRegex.MatchString(email)
}
