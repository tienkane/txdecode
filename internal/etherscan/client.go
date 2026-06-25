// Package etherscan fetches a verified contract's ABI from the Etherscan V2
// API. ABI/source endpoints are free on every supported chain, but a key is
// still required; when absent or a contract is unverified, txdecode falls back
// to the 4byte directory.
package etherscan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://api.etherscan.io/v2/api"

// ErrNotVerified means the contract has no published (verified) source/ABI.
var ErrNotVerified = errors.New("contract source code not verified")

// Client talks to one chain's Etherscan V2 endpoint.
type Client struct {
	APIKey  string
	ChainID int64
	HTTP    *http.Client
}

// New builds a client with a sane default HTTP timeout.
func New(chainID int64, apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{APIKey: apiKey, ChainID: chainID, HTTP: httpClient}
}

type envelope struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Result  string `json:"result"`
}

// GetABI returns the verified ABI JSON for a contract address. It returns
// ErrNotVerified when the contract has no published ABI.
func (c *Client) GetABI(ctx context.Context, address string) (string, error) {
	q := url.Values{}
	q.Set("chainid", strconv.FormatInt(c.ChainID, 10))
	q.Set("module", "contract")
	q.Set("action", "getabi")
	q.Set("address", address)
	q.Set("apikey", c.APIKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}

	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return "", fmt.Errorf("etherscan getabi: decode: %w", err)
	}
	if env.Status != "1" {
		if strings.Contains(strings.ToLower(env.Result+env.Message), "not verified") {
			return "", ErrNotVerified
		}
		msg := env.Result
		if msg == "" {
			msg = env.Message
		}
		return "", fmt.Errorf("etherscan getabi: %s", msg)
	}
	return env.Result, nil
}
