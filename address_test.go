package emailverifier

import (
	"strings"
	"testing"
)

var (
	samples = []struct {
		mail   string
		format bool
	}{
		{mail: "example@domain.com", format: true},
		{mail: "support@yahoo.com", format: true},
		{mail: " jerry@gmail.com", format: false},
		{mail: "tool@163.com", format: true},
		{mail: "😀@gmail.com", format: false},
		{mail: "user@gma3il.com", format: true},
		{mail: "a_b@github.com", format: true},
		{mail: "abc@доменное.com", format: true},
	}
)

func TestCheckAddressSyntax(t *testing.T) {
	for _, s := range samples {
		address := verifier.ParseAddress(s.mail)
		if !address.Valid && s.format == true {
			t.Errorf(`"%s" check failed with an unexpected error`, s.mail)
		}
		if address.Valid && s.format == false {
			t.Errorf(`"%s" => incorrect email address`, s.mail)
		}
	}
}

func TestIsAddressValid_DomainLabels(t *testing.T) {
	tests := []struct {
		mail  string
		valid bool
	}{
		// valid addresses must keep passing
		{"user@example.com", true},
		{"user@sub.example.co.uk", true},
		{"user@my-domain.com", true},
		{"user@a.b.com", true},
		{"user@123.example.com", true},
		{"user@xn--e1afmkfd.xn--p1ai", true},
		{"abc@доменное.com", true},
		{"user@пример.рф", true},
		{"user@例え.jp", true}, //nolint:gosmopolitan // deliberate non-ASCII IDN input
		{"user@example.com.", true},
		{"user~tag@example.com", true},
		{"first.last@example.com", true},
		// '.' or '~' inside a label
		{"user@exa..mple.com", false},
		{"user@ex~ample.com", false},
		{"user@example.co..uk", false},
		{"user@example.c~m", false},
		{"user@дом..ен.com", false},
		{"user@дом~ен.com", false},
		// empty labels
		{"user@example..com", false},
		{"user@.example.com", false},
		{"user@example.com..", false},
	}
	for _, tc := range tests {
		if got := IsAddressValid(tc.mail); got != tc.valid {
			t.Errorf("IsAddressValid(%q) = %v, want %v", tc.mail, got, tc.valid)
		}
	}
}

func TestParseAddress_TrailingDotDomain(t *testing.T) {
	address := verifier.ParseAddress("exampleuser@Mailinator.com.")
	if address.Domain != "mailinator.com" {
		t.Errorf(`got domain %q, want "mailinator.com"`, address.Domain)
	}
	if !verifier.IsDisposable(address.Domain) {
		t.Errorf(`%q should be disposable`, address.Domain)
	}
}

// addressOfLength builds a well-formed address exactly n octets long, with a
// 64-octet local part and a domain of valid labels.
func addressOfLength(n int) string {
	local := strings.Repeat("a", 64)
	label := strings.Repeat("b", 63)
	last := n - len(local) - len("@") - 2*(len(label)+1) - len(".com")
	return local + "@" + label + "." + label + "." + strings.Repeat("c", last) + ".com"
}

func TestParseAddress_LengthLimit(t *testing.T) {
	longest := addressOfLength(maxAddressLength)
	if len(longest) != 254 {
		t.Fatalf("test address is %d octets, want 254", len(longest))
	}
	if !verifier.ParseAddress(longest).Valid {
		t.Errorf("a %d-octet address should be valid", len(longest))
	}

	tooLong := addressOfLength(maxAddressLength + 1)
	if s := verifier.ParseAddress(tooLong); s.Valid {
		t.Errorf("a %d-octet address should be invalid", len(tooLong))
	}
	if IsAddressValid(tooLong) {
		t.Errorf("IsAddressValid accepted a %d-octet address", len(tooLong))
	}
}

// The limit counts octets, as RFC 5321 does, so a non-ASCII address reaches it
// with fewer characters.
func TestParseAddress_LengthLimitCountsOctets(t *testing.T) {
	domain := strings.Repeat("д", 123) + "x.com" // 251 octets, 128 characters
	if s := verifier.ParseAddress("ab@" + domain); !s.Valid {
		t.Error("a 254-octet address should be valid")
	}
	if s := verifier.ParseAddress("abc@" + domain); s.Valid {
		t.Error("a 255-octet address should be invalid however few characters it has")
	}
}

func TestParseAddress_QuotedPair(t *testing.T) {
	valid := []string{
		`"a\"b"@example.com`,
		`"a\\b"@example.com`,
		`"a\b"@example.com`,
		`"simple"@example.com`,
	}
	for _, email := range valid {
		if !verifier.ParseAddress(email).Valid {
			t.Errorf("expected %q to be valid", email)
		}
	}
	invalid := []string{
		`"a"b"@example.com`,
		`"""@example.com`,
		`"a\"@example.com`,
		"\"a\rb\"@example.com",
		`"a"@"b"@example.com`,
	}
	for _, email := range invalid {
		if verifier.ParseAddress(email).Valid {
			t.Errorf("expected %q to be invalid", email)
		}
	}
}
