// Package fourbyte resolves a 4-byte function selector to candidate signatures
// using the public 4byte.directory database (no API key). Selectors collide and
// the directory is full of spam registrations, so candidates are ordered by
// ascending id — the oldest registration, which is almost always the real
// signature — first.
package fourbyte

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/tienkane/txdecode/internal/text"
)

const apiBase = "https://www.4byte.directory/api/v1/signatures/"

// Resolver looks up selectors, caching results in memory.
type Resolver struct {
	http  *http.Client
	base  string // overridable in tests
	mu    sync.Mutex
	cache map[string][]string
}

// New builds a resolver.
func New(httpClient *http.Client) *Resolver {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Resolver{http: httpClient, base: apiBase, cache: make(map[string][]string)}
}

type apiResponse struct {
	Results []struct {
		ID            int64  `json:"id"`
		TextSignature string `json:"text_signature"`
	} `json:"results"`
}

// Lookup returns candidate text signatures for a "0x"-prefixed 4-byte selector,
// most-likely-canonical first. The empty slice (with nil error) means no match.
func (r *Resolver) Lookup(ctx context.Context, selector string) ([]string, error) {
	r.mu.Lock()
	if sigs, ok := r.cache[selector]; ok {
		r.mu.Unlock()
		return sigs, nil
	}
	r.mu.Unlock()

	q := url.Values{}
	q.Set("hex_signature", selector)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.base+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("4byte: %s", resp.Status)
	}

	var ar apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		return nil, fmt.Errorf("4byte: decode: %w", err)
	}

	// Oldest registration (lowest id) first — the real signature, not spam.
	sort.Slice(ar.Results, func(i, j int) bool { return ar.Results[i].ID < ar.Results[j].ID })
	sigs := make([]string, 0, len(ar.Results))
	for _, res := range ar.Results {
		if s := text.Sanitize(res.TextSignature); s != "" {
			sigs = append(sigs, s)
		}
	}

	r.mu.Lock()
	r.cache[selector] = sigs
	r.mu.Unlock()
	return sigs, nil
}
