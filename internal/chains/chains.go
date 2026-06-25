// Package chains is the static registry of EVM chains txdecode understands. A
// chain is fully described by its id (used for the Etherscan V2 ABI lookup) and
// a default public RPC endpoint (used to fetch a transaction by hash).
package chains

import "strings"

// Chain describes one supported network.
type Chain struct {
	Name        string // canonical lowercase key used on the command line
	ID          int64  // EVM / Etherscan V2 chain id
	DisplayName string
	DefaultRPC  string // public RPC used when --rpc is not provided
}

var registry = []Chain{
	{Name: "ethereum", ID: 1, DisplayName: "Ethereum", DefaultRPC: "https://ethereum-rpc.publicnode.com"},
	{Name: "arbitrum", ID: 42161, DisplayName: "Arbitrum One", DefaultRPC: "https://arbitrum-one-rpc.publicnode.com"},
	{Name: "polygon", ID: 137, DisplayName: "Polygon PoS", DefaultRPC: "https://polygon-bor-rpc.publicnode.com"},
	{Name: "base", ID: 8453, DisplayName: "Base", DefaultRPC: "https://base-rpc.publicnode.com"},
	{Name: "optimism", ID: 10, DisplayName: "OP Mainnet", DefaultRPC: "https://optimism-rpc.publicnode.com"},
	{Name: "bsc", ID: 56, DisplayName: "BNB Smart Chain", DefaultRPC: "https://bsc-rpc.publicnode.com"},
}

var byName = func() map[string]Chain {
	m := make(map[string]Chain, len(registry))
	for _, c := range registry {
		m[c.Name] = c
	}
	return m
}()

// Lookup resolves a chain by its canonical name (case-insensitive).
func Lookup(name string) (Chain, bool) {
	c, ok := byName[strings.ToLower(strings.TrimSpace(name))]
	return c, ok
}

// Names returns every supported chain name in presentation order.
func Names() []string {
	out := make([]string, len(registry))
	for i, c := range registry {
		out[i] = c.Name
	}
	return out
}

// NamesCSV is the comma-separated chain list used in flag help text.
func NamesCSV() string { return strings.Join(Names(), ", ") }
