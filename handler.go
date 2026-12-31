package emailverifier

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// updateDisposableDomains gets domains data from source's URL
func updateDisposableDomains(source string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("get disposable domains from %s with status_code: %d", source, resp.StatusCode)
	}

	var domains []string

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if len(content) == 0 {
		return nil
	}

	if err = json.Unmarshal(content, &domains); err != nil {
		return err
	}

	// Store entries the way IsDisposable looks them up (lowercase, IDNA,
	// no trailing dot); an upstream entry spelled any other way would
	// otherwise replace the baked-in spelling with one nothing can match.
	newDomains := make(map[string]struct{}, len(domains))
	for _, v := range domains {
		v = domainToASCII(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(v)), "."))
		if v != "" {
			newDomains[v] = struct{}{}
		}
	}

	// An empty list is the same "no update" signal as an empty body,
	// which returns above; it must not wipe the baked-in domains.
	if len(newDomains) == 0 {
		return nil
	}

	// clear up invalid disposable domains
	disposableSyncDomains.Range(func(key, value interface{}) bool {
		if _, exists := newDomains[key.(string)]; !exists {
			disposableSyncDomains.Delete(key)
		}
		return true
	})

	// update new domain data
	for d := range newDomains {
		disposableSyncDomains.Store(d, struct{}{})
	}

	// The generated list has the domains in disposable_allowlist.txt removed
	// already; take them out of what was just fetched too, or the first
	// refresh reinstates every one of them.
	for d := range allowedDisposableDomains {
		disposableSyncDomains.Delete(d)
	}

	// add additionalDisposableDomains again -- after the allowlist, so a
	// caller who explicitly adds one of those domains still gets it back
	additionalDisposableDomains.Range(func(key, _ interface{}) bool {
		disposableSyncDomains.Store(key, struct{}{})
		return true
	})
	return nil
}
