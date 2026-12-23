package emailverifier

import (
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(emailRegexString)

// maxAddressLength is the longest address SMTP can carry: RFC 5321 limits a
// path to 256 octets, and two of those are the angle brackets around it (RFC
// 3696 erratum 1690). Anything longer cannot be delivered, and checking the
// length first keeps an oversized input away from the regex and the checks
// that follow it, whose cost grows with the input.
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
// and is no longer than SMTP allows.
func IsAddressValid(email string) bool {
	if len(email) > maxAddressLength {
		return false
	}
	return emailRegex.MatchString(email)
}
