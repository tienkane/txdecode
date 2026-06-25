package decode

import (
	"context"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/tienkane/txdecode/internal/chains"
	"github.com/tienkane/txdecode/internal/etherscan"
	"github.com/tienkane/txdecode/internal/fourbyte"
)

// Options configures a decode.
type Options struct {
	Chain         chains.Chain
	EtherscanKey  string // optional; upgrades decoding to verified ABIs
	RPCURL        string // optional; overrides the chain's default public RPC
	To            string // target contract for raw-calldata mode (enables ABI lookup)
	ForceCalldata bool   // treat the input as calldata even if it looks like a tx hash
	HTTPClient    *http.Client
}

// Result is a decoded transaction or calldata blob.
type Result struct {
	Kind  string `json:"kind"` // "transaction" | "calldata"
	Chain string `json:"chain"`
	Hash  string `json:"hash,omitempty"`
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Value string `json:"value,omitempty"` // wei
	Call  *Call  `json:"call"`
}

// Decode resolves an input that is either a transaction hash (fetched from the
// chain) or a raw 0x calldata blob, into a decoded call tree.
func Decode(ctx context.Context, input string, opts Options) (*Result, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("no input: pass a transaction hash or 0x calldata")
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	var es *etherscan.Client
	if opts.EtherscanKey != "" {
		es = etherscan.New(opts.Chain.ID, opts.EtherscanKey, httpClient)
	}
	res := newResolver(es, fourbyte.New(httpClient))

	if isTxHash(input) && !opts.ForceCalldata {
		return decodeTx(ctx, input, opts, res)
	}

	data, err := hexutil.Decode(ensure0x(input))
	if err != nil {
		return nil, fmt.Errorf("invalid calldata (expected 0x hex): %w", err)
	}
	to := normAddress(opts.To)
	return &Result{
		Kind:  "calldata",
		Chain: opts.Chain.Name,
		To:    to,
		Call:  res.resolveCall(ctx, to, data, 0),
	}, nil
}

func decodeTx(ctx context.Context, hash string, opts Options, res *resolver) (*Result, error) {
	rpc := opts.RPCURL
	if rpc == "" {
		rpc = opts.Chain.DefaultRPC
	}
	client, err := ethclient.DialContext(ctx, rpc)
	if err != nil {
		return nil, fmt.Errorf("dial rpc %q: %w", rpc, err)
	}
	defer client.Close()

	tx, _, err := client.TransactionByHash(ctx, common.HexToHash(hash))
	if err != nil {
		return nil, fmt.Errorf("fetch transaction %s on %s: %w (if this is calldata rather than a tx hash, pass --calldata)", hash, opts.Chain.DisplayName, err)
	}

	result := &Result{Kind: "transaction", Chain: opts.Chain.Name, Hash: hash, Value: tx.Value().String()}
	if from, err := types.Sender(types.LatestSignerForChainID(big.NewInt(opts.Chain.ID)), tx); err == nil {
		result.From = from.Hex()
	}
	if tx.To() == nil {
		result.Call = &Call{Source: SourceUnknown, Note: "contract creation transaction (no call target)"}
		return result, nil
	}
	result.To = tx.To().Hex()
	result.Call = res.resolveCall(ctx, result.To, tx.Data(), 0)
	return result, nil
}

func isTxHash(s string) bool {
	if len(s) != 66 || !strings.HasPrefix(s, "0x") {
		return false
	}
	for _, c := range s[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func ensure0x(s string) string {
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		return "0x" + s[2:]
	}
	return "0x" + s
}

func normAddress(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" || !common.IsHexAddress(addr) {
		return ""
	}
	return common.HexToAddress(addr).Hex()
}
