package emailverifier

import (
	"net"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/dns/dnsmessage"
)

func TestCheckEmailOK_SMTPHostNotExists(t *testing.T) {
	var (
		// trueVal  = true
		username = "email_username"
		domain   = "domainnotexists.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: false,
		Disposable:   false,
		RoleAccount:  false,
		Reachable:    reachableNo,
		Free:         false,
		SMTP:         nil,
	}
	require.ErrorContains(t, err, ErrNoSuchHost)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmailOK_SMTPHostExists_NotCatchAll(t *testing.T) {
	requireLiveSMTP(t)

	var (
		// trueVal  = true
		username = "email_username"
		domain   = "github.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: true,
		Reachable:    reachableUnknown,
		Disposable:   false,
		RoleAccount:  false,
		Free:         false,
		SMTP: &SMTP{
			HostExists:  true,
			FullInbox:   false,
			CatchAll:    true,
			Deliverable: false,
			Disabled:    false,
		},
	}
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmailOK_SMTPHostExists_FreeDomain(t *testing.T) {
	requireLiveSMTP(t)

	var (
		// trueVal  = true
		username = "email_username"
		domain   = "gmail.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: true,
		Reachable:    reachableNo,
		Disposable:   false,
		RoleAccount:  false,
		Free:         true,
		SMTP: &SMTP{
			HostExists:  true,
			FullInbox:   false,
			CatchAll:    false,
			Deliverable: false,
			Disabled:    false,
		},
	}
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmail_ErrorSyntax(t *testing.T) {
	var (
		// trueVal  = true
		username = ""
		domain   = "yahoo.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   "",
			Valid:    false,
		},
		HasMxRecords: false,
		Reachable:    reachableUnknown,
		Disposable:   false,
		RoleAccount:  false,
		Free:         false,
		SMTP:         nil,
	}
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmail_Disposable(t *testing.T) {
	var (
		// trueVal  = true
		username = "exampleuser"
		// Listed by six of the upstreams behind the disposable list and with
		// no DNS records, which is what the rest of this expectation assumes.
		// The previous fixture, zzjbfwqi.shop, was only in the list this repo
		// used to build from, and passed after that change only because an
		// earlier test left it in the package-level set.
		domain  = "spambox.us"
		address = username + "@" + domain
		email   = address
	)

	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: false,
		Reachable:    reachableUnknown,
		Disposable:   true,
		RoleAccount:  false,
		Free:         false,
		SMTP:         nil,
	}
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmail_Disposable_override(t *testing.T) {
	var (
		username = "exampleuser"
		domain   = "iamdisposableemail.test"
		address  = username + "@" + domain
		email    = address
	)

	verifier := NewVerifier().EnableSMTPCheck().AddDisposableDomains([]string{"iamdisposableemail.test"})
	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: false,
		Reachable:    reachableUnknown,
		Disposable:   true,
		RoleAccount:  false,
		Free:         false,
		SMTP:         nil,
	}
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmail_RoleAccount(t *testing.T) {
	requireLiveSMTP(t)

	var (
		// trueVal  = true
		username = "admin"
		domain   = "github.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: true,
		Reachable:    reachableUnknown,
		Disposable:   false,
		RoleAccount:  true,
		Free:         false,
		SMTP: &SMTP{
			HostExists:  true,
			FullInbox:   false,
			CatchAll:    true,
			Deliverable: false,
			Disabled:    false,
		},
	}
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestCheckEmail_DisabledSMTPCheck(t *testing.T) {
	var (
		// trueVal  = true
		username = "email_username"
		domain   = "randomain.com"
		address  = username + "@" + domain
		email    = address
	)

	verifier.DisableSMTPCheck()
	ret, err := verifier.Verify(email)
	expected := Result{
		Email: email,
		Syntax: Syntax{
			Username: username,
			Domain:   domain,
			Valid:    true,
		},
		HasMxRecords: true,
		Disposable:   false,
		RoleAccount:  false,
		Reachable:    reachableUnknown,
		Free:         false,
		SMTP:         nil,
	}
	verifier.EnableSMTPCheck()
	require.NoError(t, err)
	assert.Equal(t, &expected, ret)
}

func TestNewVerifierOK_AutoUpdateDisposable(t *testing.T) {
	verifier.EnableAutoUpdateDisposable()
}

func TestNewVerifierOK_EnableAutoUpdateDisposable(t *testing.T) {
	verifier.EnableAutoUpdateDisposable()
}

func TestNewVerifierOK_AutoUpdateDisposableDuplicate(t *testing.T) {
	verifier.DisableAutoUpdateDisposable()

	verifier.EnableAutoUpdateDisposable()
	verifier.DisableAutoUpdateDisposable()

	verifier.EnableAutoUpdateDisposable()
	verifier.DisableAutoUpdateDisposable()
	verifier.EnableAutoUpdateDisposable()
}

func TestStopCurrentSchedule_ScheduleIsNil(t *testing.T) {
	verifier.schedule = nil
	verifier.stopCurrentSchedule()
}

func TestStopCurrentScheduleOK(t *testing.T) {
	verifier.EnableAutoUpdateDisposable()
	verifier.stopCurrentSchedule()
}

func TestCheckEmail_EnableDomainSuggest(t *testing.T) {
	var (
		// trueVal  = true
		username = "email_username"
		domain   = "hotmail.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, _ := NewVerifier().EnableDomainSuggest().Verify(email)

	assert.Empty(t, ret.Suggestion)
}

func TestCheckEmail_EnableDomainSuggest_Gmail(t *testing.T) {
	var (
		// trueVal  = true
		username = "email_username"
		domain   = "gmai.com"
		address  = username + "@" + domain
		email    = address
	)

	ret, _ := verifier.EnableDomainSuggest().Verify(email)

	assert.Equal(t, "gmail.com", ret.Suggestion)
}

func TestNewVerifierOK_DefaultResolver(t *testing.T) {
	v := NewVerifier()
	assert.Nil(t, v.resolver)
	assert.Same(t, net.DefaultResolver, v.dnsResolver())
}

// A Verifier built as a literal never goes through NewVerifier, so the nil
// default has to hold there too, or CheckSMTP would call a nil func.
func TestNewVerifierOK_DefaultSMTPClient(t *testing.T) {
	for _, v := range []*Verifier{NewVerifier(), {}} {
		assert.Nil(t, v.newClient)
		assert.Equal(t, reflect.ValueOf(newSMTPClient).Pointer(), reflect.ValueOf(v.smtpClient()).Pointer())
	}
}

func TestVerifier_Resolver(t *testing.T) {
	customResolver := &net.Resolver{PreferGo: true}

	v := NewVerifier().Resolver(customResolver)

	assert.Same(t, customResolver, v.resolver)
	assert.Same(t, customResolver, v.dnsResolver())
}

func TestVerifier_Resolver_NilRestoresDefault(t *testing.T) {
	customResolver := &net.Resolver{PreferGo: true}

	v := NewVerifier().Resolver(customResolver)
	assert.Same(t, customResolver, v.dnsResolver())

	v.Resolver(nil)

	assert.Same(t, net.DefaultResolver, v.dnsResolver())
}

// net.DefaultResolver must be read at lookup time, not captured when the
// Verifier is built. Callers who replace the global -- the only way to redirect
// lookups before Resolver() existed -- would otherwise be silently ignored,
// since NewVerifier is commonly called during package variable initialisation,
// before any init() that installs the replacement.
func TestVerifier_DefaultResolverReadAtCallTime(t *testing.T) {
	original := net.DefaultResolver
	t.Cleanup(func() { net.DefaultResolver = original })

	v := NewVerifier()

	replacement := &net.Resolver{PreferGo: true}
	net.DefaultResolver = replacement

	assert.Same(t, replacement, v.dnsResolver())
}

// The catch-all probe's outcome, not SMTP.CatchAll, decides whether an address
// is unverifiable. CatchAll is also true when the probe never ran and when it
// could not conclude, which used to turn a definite refusal into "unknown".
func TestCalculateReachable(t *testing.T) {
	v := NewVerifier().EnableSMTPCheck()

	cases := []struct {
		name     string
		smtp     SMTP
		catchAll catchAllOutcome
		want     string
	}{
		{"address accepted", SMTP{HostExists: true, Deliverable: true}, catchAllRefused, reachableYes},
		{"address refused, probe ruled a catch-all out", SMTP{HostExists: true}, catchAllRefused, reachableNo},
		{"address refused, probe disabled", SMTP{HostExists: true, CatchAll: true}, catchAllNotRun, reachableNo},
		{"address accepted, probe disabled", SMTP{HostExists: true, CatchAll: true, Deliverable: true}, catchAllNotRun, reachableYes},
		{"probe established a catch-all domain", SMTP{HostExists: true, CatchAll: true}, catchAllAccepted, reachableUnknown},
		{"probe inconclusive, address never reached", SMTP{HostExists: true, CatchAll: true}, catchAllInconclusive, reachableUnknown},
	}

	for _, c := range cases {
		t.Run(c.name, func(tt *testing.T) {
			assert.Equal(tt, c.want, v.calculateReachable(&c.smtp, c.catchAll))
		})
	}
}

func TestCalculateReachable_SMTPCheckDisabled(t *testing.T) {
	assert.Equal(t, reachableUnknown, NewVerifier().calculateReachable(nil, catchAllNotRun))
}

func TestReachableConstants(t *testing.T) {
	assert.Equal(t, "yes", ReachableYes)
	assert.Equal(t, "no", ReachableNo)
	assert.Equal(t, "unknown", ReachableUnknown)
}

func TestCheckEmail_Disposable_overrideNormalized(t *testing.T) {
	verifier := NewVerifier().AddDisposableDomains([]string{"IamDisposable-Upper.test", "münchen-disposable.test"})

	assert.True(t, verifier.IsDisposable(verifier.ParseAddress("exampleuser@IamDisposable-Upper.test").Domain))
	assert.True(t, verifier.IsDisposable("münchen-disposable.test"))
	verifier.AddDisposableDomains([]string{"foo-upper.test"})
	assert.True(t, verifier.IsDisposable("Foo-Upper.test"))
}

// The MX lookup is the first network step of Verify, so it is where a failing
// resolver is most often met. It has to be read the way CheckSMTP reads the
// same failure: a resolver that could not answer is "try again later", the
// address is not judged, and the *net.DNSError stays reachable.
func TestVerify_MXLookupServfailIsTryAgainLater(t *testing.T) {
	f := newFakeDNS(t, nil, dnsmessage.RCodeServerFailure)
	v := NewVerifier().Resolver(f.resolver())

	ret, err := v.Verify("nobody@example.com")
	require.Error(t, err)
	assert.Equal(t, reachableUnknown, ret.Reachable)

	var le *LookupError
	require.ErrorAs(t, err, &le)
	assert.Equal(t, ErrTryAgainLater, le.Message)
	assert.Contains(t, le.Details, "server misbehaving")

	var dnsErr *net.DNSError
	require.ErrorAs(t, err, &dnsErr)
	assert.True(t, dnsErr.IsTemporary)
}

func TestVerify_MXLookupNXDomainIsNoSuchHost(t *testing.T) {
	f := newFakeDNS(t, nil, dnsmessage.RCodeNameError)
	v := NewVerifier().Resolver(f.resolver())

	ret, err := v.Verify("nobody@example.com")
	require.Error(t, err)
	assert.Equal(t, reachableNo, ret.Reachable)

	var le *LookupError
	require.ErrorAs(t, err, &le)
	assert.Equal(t, ErrNoSuchHost, le.Message)

	var dnsErr *net.DNSError
	require.ErrorAs(t, err, &dnsErr)
	assert.True(t, dnsErr.IsNotFound)
}

// example.com publishes a null MX (RFC 7505), which says that it accepts no mail.
func TestVerify_NullMX(t *testing.T) {
	f := newFakeDNS(t, []string{"."}, dnsmessage.RCodeSuccess)
	v := NewVerifier().Resolver(f.resolver())

	mx, err := v.CheckMX("example.com")
	require.NoError(t, err)
	assert.False(t, mx.HasMXRecord)
	assert.Len(t, mx.Records, 1)

	ret, err := v.Verify("nobody@example.com")
	require.NoError(t, err)
	assert.False(t, ret.HasMxRecords)
	assert.Equal(t, reachableNo, ret.Reachable)

	ret, err = v.EnableSMTPCheck().Verify("nobody@example.com")
	assert.False(t, ret.HasMxRecords)
	assert.Equal(t, reachableNo, ret.Reachable)
	var le *LookupError
	require.ErrorAs(t, err, &le)
	assert.Equal(t, ErrNoSuchHost, le.Message)
	assert.Contains(t, le.Details, "null MX")
}

func TestVerify_OrdinaryMXIsNotNull(t *testing.T) {
	for _, hosts := range [][]string{{"mail.example.com."}, {".", "mail.example.com."}} {
		f := newFakeDNS(t, hosts, dnsmessage.RCodeSuccess)

		ret, err := NewVerifier().Resolver(f.resolver()).Verify("nobody@example.com")
		require.NoError(t, err)
		assert.True(t, ret.HasMxRecords)
		assert.Equal(t, reachableUnknown, ret.Reachable)
	}
}
