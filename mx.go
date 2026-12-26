package emailverifier

import (
	"context"
	"net"
)

// Mx is detail about the Mx host
type Mx struct {
	HasMXRecord bool      // whether has 1 or more MX record; false for a null MX
	Records     []*net.MX // represent DNS MX records
}

// CheckMX will return the DNS MX records for the given domain name sorted by preference.
func (v *Verifier) CheckMX(domain string) (*Mx, error) {
	domain = domainToASCII(domain)
	mx, err := v.dnsResolver().LookupMX(context.Background(), domain)
	if err != nil && len(mx) == 0 {
		return nil, err
	}
	return &Mx{
		HasMXRecord: len(mx) > 0 && !isNullMX(mx),
		Records:     mx,
	}, nil
}

// isNullMX reports whether records are a null MX: a single record whose host is
// the root, with which a domain states that it accepts no mail (RFC 7505).
func isNullMX(records []*net.MX) bool {
	return len(records) == 1 && records[0].Host == "."
}
