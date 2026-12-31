## [Change log](https://github.com/AfterShip/email-verifier/releases)

Unreleased
----------
* Fix: `SMTP.FullInbox` and `SMTP.Disabled` describe the address that was asked about. They were set from the reply to the random address of the catch-all probe, and the reply about the address itself was discarded [#262](https://github.com/AfterShip/email-verifier/pull/262)
* Fix: A null MX (RFC 7505), with which a domain such as `example.com` says that it accepts no mail, no longer counts as an MX record. `CheckMX` returns `HasMXRecord: false`, and `Verify` returns `HasMxRecords: false` and `Reachable` `no` [#259](https://github.com/AfterShip/email-verifier/pull/259)
* Internal: The tests that need outbound port 25 are skipped unless `EMAIL_VERIFIER_LIVE_SMTP=1`, so `make test` passes where the port is blocked. `make test-live` and a weekly workflow run them [#261](https://github.com/AfterShip/email-verifier/pull/261)
* Fix: `IsAddressValid` and `ParseAddress` reject an unescaped quote inside a quoted local part, so `"a"@evil.com,"b"@example.com` no longer passes as one address [#263](https://github.com/AfterShip/email-verifier/pull/263)
* Fix: `IsFreeDomain` ignores case, as `IsDisposable` does, so `GMAIL.COM` is reported as free [#264](https://github.com/AfterShip/email-verifier/pull/264)
* Fix: `EnableAutoUpdateDisposable` keeps the current list when the download has no domains; a body of `[]` used to remove every one. Downloaded domains are normalized as `AddDisposableDomains` does [#267](https://github.com/AfterShip/email-verifier/pull/267)
* Fix: The built-in disposable list keeps only the domains that a trusted source vouches for, plus 2,391 whose mail server or site is a disposable-mail service: 39,844 instead of 75,258. Companies and mail providers such as `xmail.com`, `yandex.net` and `compaq.com` are no longer reported as disposable. `EnableAutoUpdateDisposable()` still loads the whole upstream list [#NNN](https://github.com/AfterShip/email-verifier/pull/NNN). Reported in [#260](https://github.com/AfterShip/email-verifier/issues/260)

v1.6.0
----------
* Internal: Lint the whole repository rather than only changed lines, clearing 42 pre-existing findings; enable `usestdlibvars` and `intrange`; fix six error assertions that only checked that an error was non-nil [#217](https://github.com/AfterShip/email-verifier/pull/217)
* Fix: `Reachable` is `no`, not `unknown`, when the mail server explicitly refuses the address and `DisableCatchAllCheck()` is in effect. `SMTP.CatchAll` was set before the catch-all probe ran and only ever cleared by a 550-class refusal, so with the probe disabled it stayed `true` and suppressed the verdict the address check had already produced [#220](https://github.com/AfterShip/email-verifier/pull/220)
* Feature: `LookupError.EnhancedCode()` exposes the RFC 3463 enhanced status code a server sent, for example `5.1.1`. The class digit is dependable, the subject digit is not a verdict -- Yandex answers an unknown recipient with the same `5.7.1` that Apple uses to say our sending IP is blocklisted -- and it is empty for the providers that send no code at all [#222](https://github.com/AfterShip/email-verifier/pull/222)
* Fix: `LookupError.Details`, and `Message` for a reply code the classifier does not recognise, carry the SMTP reply as it arrived rather than Go's `%q` rendering of it, which added quotes and escaped the newlines of a multi-line reply. A transient 4xx is no longer read as a permanent statement about the recipient [#223](https://github.com/AfterShip/email-verifier/pull/223)
* Fix: A proxy dialer registered with `proxy.RegisterDialerType` that has no `DialContext` no longer panics. The README and `Proxy()` now say only `socks5` and `socks5h` work out of the box; `socks4` and `socks4a` were still documented but stopped working in v1.3.2, when the proxy library changed [#224](https://github.com/AfterShip/email-verifier/pull/224)
* Fix: `IsFreeDomain` no longer reports `easypost.com` and `poetic.com` as free providers. Both upstream free lists still carry them, so `cmd/build_metadata/free_domains_excluded.txt` now lists domains to subtract when `free.txt` is generated, and `update.sh` fails if an entry is no longer in any source [#248](https://github.com/AfterShip/email-verifier/pull/248). Reported in [#244](https://github.com/AfterShip/email-verifier/pull/244) and [#246](https://github.com/AfterShip/email-verifier/pull/246)
* Internal: `update.sh` runs again. The upstream disposable list dropped all six domains in `cmd/build_metadata/disposable_allowlist.txt` on 2026-09-30, and its stale-entry check has refused to publish since. The allowlist is now empty; nothing changes for callers, since neither the generated list nor upstream has those domains [#249](https://github.com/AfterShip/email-verifier/pull/249)
* Fix: A DNS resolver failure is `Try again later` instead of the raw Go error, and a lookup or proxy failure is no longer `Blocked by mail server` just because the hostname contains a blocklist keyword [#242](https://github.com/AfterShip/email-verifier/pull/242)
* Fix: `SuggestDomain` replaces only the last label when it corrects the top-level domain, so `conference.con` is suggested as `conference.com` and not `comference.com` [#250](https://github.com/AfterShip/email-verifier/pull/250)
* Fix: `AddDisposableDomains` stores domains lowercased and as punycode, and `IsDisposable` lowercases its argument, so a domain added or looked up with capitals or non-ASCII letters is matched [#251](https://github.com/AfterShip/email-verifier/pull/251)
* Fix: `ParseAddress` strips a trailing dot from the domain, so `user@mailinator.com.` is checked against the disposable list. `Syntax.Domain` no longer keeps the trailing dot [#252](https://github.com/AfterShip/email-verifier/pull/252)
* Fix: `SuggestDomain` compares a domain only against common providers rather than every free provider, counts two swapped letters as one edit, breaks ties the same way every run, and no longer rewrites a top-level domain that is on the public suffix list, so `gamil.com` is suggested as `gmail.com` and not `tamil.com`, and `yahoo.cl` is left alone [#253](https://github.com/AfterShip/email-verifier/pull/253)
* Fix: `Verify` returns a failed MX lookup as a `*LookupError` classified like `CheckSMTP` since #242, so SERVFAIL is `Try again later`, rather than the raw `*net.DNSError`; use `errors.As`, not a type assertion, to reach the cause [#254](https://github.com/AfterShip/email-verifier/pull/254)
* Fix: `ParseAddress` and `IsAddressValid` reject an address longer than 254 octets, the limit RFC 3696 erratum 1690 gives, and `SuggestDomain` skips a domain longer than the 253 octets DNS allows. A megabyte-long domain passed the syntax check and cost `SuggestDomain` most of a second [#255](https://github.com/AfterShip/email-verifier/pull/255)
* Fix: `IsAddressValid` and `ParseAddress` reject a domain with `.` or `~` inside a label, such as `user@exa..mple.com`, which passed while `user@example..com` did not; `Verify` now reports such an address as invalid syntax instead of looking up its MX [#256](https://github.com/AfterShip/email-verifier/pull/256)

v1.5.0
----------
* **Breaking**: Supported Go versions are now the three most recent releases, and `go.mod` requires the oldest of them, Go 1.25. The versions of `golang.org/x/net` and `golang.org/x/text` that fix [GO-2026-5026](https://pkg.go.dev/vuln/GO-2026-5026) and [GO-2026-5970](https://pkg.go.dev/vuln/GO-2026-5970) require it, and both were reachable from `Verify`, `CheckMX` and `CheckSMTP` through `idna.ToASCII` -- the second of them an infinite loop on caller-supplied input [#212](https://github.com/AfterShip/email-verifier/pull/212)
* Fix: `AddDisposableDomains` no longer races the refresh that `EnableAutoUpdateDisposable()` schedules. Calling it from another goroutine while a refresh was running was a `fatal error: concurrent map iteration and map write`, which brings the process down and no `recover` can catch [#211](https://github.com/AfterShip/email-verifier/pull/211)
* Fix: A small allowlist, `cmd/build_metadata/disposable_allowlist.txt`, keeps real providers the upstream list misclassifies out of the disposable set -- currently `hush.com`, `lavabit.com`, `mail2world.com`, `qmail.com`, `4x4man.com` and `alphafrau.de`. It applies to the generated list and to every `EnableAutoUpdateDisposable()` refresh, and since the free list is the free candidates minus the disposable one, these domains are now reported free rather than neither [#209](https://github.com/AfterShip/email-verifier/pull/209)
* **Breaking**: The generated disposable list now comes from the same source `EnableAutoUpdateDisposable()` fetches at runtime. The two had diverged, so enabling auto-update used to replace most of the baked-in list; it is now a no-op. `IsDisposable` gains 37679 domains and loses 96017, the vast majority of which no longer resolve [#208](https://github.com/AfterShip/email-verifier/pull/208)
* Fix: The free-domain list is built from its original sources instead of an aggregate that had begun merging disposable blocklists into itself. `IsFreeDomain` and `SuggestDomain` no longer treat throwaway domains as free providers, 108 carrier and portal mailboxes are recognised, and `IsFreeDomain("atlanticbb.net")` works -- the generated key carried a stray no-break space [#207](https://github.com/AfterShip/email-verifier/pull/207)
* Fix: `IsRoleAccount` recognises `cto`, `ctos`, `cfo` and `cfos`. They were added to the source list in December 2025 but the generated map was never rebuilt, so they returned `false` until now [#205](https://github.com/AfterShip/email-verifier/pull/205)
* Feature: Support a custom DNS resolver for MX and SMTP host lookups via `Resolver()` [#191](https://github.com/AfterShip/email-verifier/pull/191)
* Fix: `Verify` keeps the SMTP result when the exchange fails partway. `SMTP` used to come back nil, which could not distinguish a host that never answered from one that answered and refused the sender [#201](https://github.com/AfterShip/email-verifier/pull/201)
* Fix: `Reachable` is `no`, not `unknown`, when the MX lookup fails with `no such host`, and `Verify` returns `ErrNoSuchHost` [#139](https://github.com/AfterShip/email-verifier/pull/139)
* Fix: `Suggestion` is filled in for disposable domains, which used to return early before the suggestion was computed [#140](https://github.com/AfterShip/email-verifier/pull/140)
* **Breaking**: The free-domain sources drop six forks of one 2014 gist for the list they were forked from. One of the six was contributing throwaway domains rather than providers -- 77% of its 23,882 entries appear on disposable blocklists -- so `IsFreeDomain` loses 2,009 domains it should not have had [#169](https://github.com/AfterShip/email-verifier/pull/169)
* **Breaking**: `LookupError` wraps the error it was derived from, reachable via `errors.Is`/`errors.As`. `ParseSMTPError` no longer returns a nil `*LookupError` for a non-nil input. Adds an unexported field, so whole-struct comparison against a `LookupError` literal no longer matches [#202](https://github.com/AfterShip/email-verifier/pull/202)
* **Breaking**: Remove the non-functional Yahoo API verifier; `EnableAPIVerifier(YAHOO)` and the `YAHOO` constant are gone [#198](https://github.com/AfterShip/email-verifier/pull/198)
* Fix: Yahoo API test panic no longer aborts the test suite [#196](https://github.com/AfterShip/email-verifier/pull/196)

v1.4.1
----------
* Feature: Configurable timeouts via `ConnectTimeout()` and `OperationTimeout()` [#110](https://github.com/AfterShip/email-verifier/pull/110)
* **Breaking**: Remove the Gmail API verifier; `EnableAPIVerifier(GMAIL)` and the `GMAIL` constant are gone [#113](https://github.com/AfterShip/email-verifier/pull/113)
* Update the free domain sources and rebuild the generated metadata [#127](https://github.com/AfterShip/email-verifier/pull/127)
* Update Dependencies

v1.4.0
----------
* Feature: Support Gmail&Yahoo SMTP check by API [#88](https://github.com/AfterShip/email-verifier/pull/88)
* Optimization: Return HasMXRecord as true when at least one valid mx records exist [#94](https://github.com/AfterShip/email-verifier/pull/94)
* Update Dependencies

v1.3.3
----------
* Making catchAll detection optional [#76](https://github.com/AfterShip/email-verifier/pull/76)
* When the user enables `EnableAutoUpdateDisposable()`, the disposable domains configuration is updated once by default.
* Update test cases
* Update Dependencies

v1.3.2
----------
* Uses x/net/proxy to fix issue when using SOCKS5

v1.3.1
----------
* Fix a bug: `IsDisposable()` matches the complete email domain
* Update dependent metadata
* Update Dependencies

v1.3.0
----------
* Support setting SOCKS5 proxy to perform `CheckSMTP()`
* Make pkg compatible with earlier versions of Go

v1.2.0
----------
* Support adding custom disposable email domains 
* Fix a wrong reference in README 
* Update dependent metadata  
* Update Dependencies

v1.1.0
----------
* Performance optimization:
    * reduce Result struct size from 96 to 80
    * `ParseAddress()` return `Syntax` instead of reference, for reducing GC pressure and improve memory locality.
* Provide a simple API server
* Bugfix: gravatar images may not exist

v1.0.3
----------
* Add a New feature: domain suggestion (typo check)

v1.0.2
----------
* Add build metadata tools to generate metadata_*.go files 
* Update load meta data logic
