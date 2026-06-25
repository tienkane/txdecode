package decode

import (
	"context"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common/hexutil"

	"github.com/tienkane/txdecode/internal/etherscan"
	"github.com/tienkane/txdecode/internal/fourbyte"
)

// resolver decodes a single call's selector and arguments, trying the most
// authoritative source first. It is used by a single Decode call whose recursion
// is sequential, so the simple check-then-fetch caches below are sufficient (no
// concurrent callers to stampede).
type resolver struct {
	es *etherscan.Client  // may be nil (no API key)
	fb *fourbyte.Resolver // 4byte fallback

	mu       sync.Mutex
	abiCache map[string]*abi.ABI // by lowercase address; nil = fetched, unverified
}

func newResolver(es *etherscan.Client, fb *fourbyte.Resolver) *resolver {
	return &resolver{es: es, fb: fb, abiCache: make(map[string]*abi.ABI)}
}

// maxDepth bounds recursion into nested batch wrappers.
const maxDepth = 6

// resolveCall decodes one call targeting `to` (which may be empty for raw
// calldata) and recurses into batch wrappers. It never returns nil.
func (r *resolver) resolveCall(ctx context.Context, to string, data []byte, depth int) *Call {
	call := &Call{To: to}
	switch {
	case len(data) == 0:
		call.Source = SourceUnknown
		call.Note = "empty calldata (plain value transfer or fallback)"
		return call
	case len(data) < 4:
		call.Source = SourceUnknown
		call.Raw = hexutil.Encode(data)
		call.Note = "calldata shorter than a 4-byte selector"
		return call
	}
	call.Selector = hexutil.Encode(data[:4])

	if method, values, source := r.decodeViaABI(ctx, to, data); method != nil {
		call.Method = method.RawName
		call.Signature = sigString(method)
		call.Source = source
		call.Args = argsFromMethod(method, values)
		call.Risks = assessRisk(call.Selector, values)
		if depth < maxDepth {
			for _, inner := range extractInner(call.Selector, to, values) {
				call.Inner = append(call.Inner, r.resolveCall(ctx, inner.To, inner.Data, depth+1))
			}
		}
		return call
	}

	if sig, values, ok := r.decodeVia4byte(ctx, data); ok {
		call.Method = methodName(sig)
		call.Signature = sig
		call.Source = SourceFourByte
		call.Args = argsFromSig(sig, values)
		call.Risks = assessRisk(call.Selector, values) // close the gap if a known selector reaches here
		return call
	}

	call.Source = SourceUnknown
	call.Raw = hexutil.Encode(data)
	call.Note = "unknown function selector"
	return call
}

// decodeViaABI tries the verified Etherscan ABI (when a key and address are
// available) then the bundled built-in ABI.
func (r *resolver) decodeViaABI(ctx context.Context, to string, data []byte) (*abi.Method, []interface{}, Source) {
	if r.es != nil && to != "" {
		if a := r.contractABI(ctx, to); a != nil {
			if m, err := a.MethodById(data[:4]); err == nil {
				if vals, err := m.Inputs.Unpack(data[4:]); err == nil {
					return m, vals, SourceEtherscan
				}
			}
		}
	}
	if m, err := builtinABI.MethodById(data[:4]); err == nil {
		if vals, err := m.Inputs.Unpack(data[4:]); err == nil {
			return m, vals, SourceBuiltin
		}
	}
	return nil, nil, SourceUnknown
}

// contractABI fetches and caches a contract's verified ABI (negative results
// included).
func (r *resolver) contractABI(ctx context.Context, to string) *abi.ABI {
	key := strings.ToLower(to)
	r.mu.Lock()
	if a, ok := r.abiCache[key]; ok {
		r.mu.Unlock()
		return a
	}
	r.mu.Unlock()

	var parsed *abi.ABI
	if raw, err := r.es.GetABI(ctx, to); err == nil {
		if a, err := abi.JSON(strings.NewReader(raw)); err == nil {
			parsed = &a
		}
	}

	r.mu.Lock()
	r.abiCache[key] = parsed
	r.mu.Unlock()
	return parsed
}

// decodeVia4byte resolves the selector through 4byte.directory and returns the
// first candidate signature that decodes cleanly.
func (r *resolver) decodeVia4byte(ctx context.Context, data []byte) (string, []interface{}, bool) {
	if r.fb == nil {
		return "", nil, false
	}
	sigs, err := r.fb.Lookup(ctx, hexutil.Encode(data[:4]))
	if err != nil {
		return "", nil, false
	}
	for _, sig := range sigs {
		if vals, ok := decodeBySig(sig, data); ok {
			return sig, vals, true
		}
	}
	return "", nil, false
}

// decodeBySig decodes calldata against a flat signature string (no tuples). It
// returns ok=false when the signature has a type the flat parser can't build or
// the calldata doesn't unpack — which also filters most selector-collision spam.
func decodeBySig(sig string, data []byte) ([]interface{}, bool) {
	open := strings.IndexByte(sig, '(')
	if open < 0 || !strings.HasSuffix(sig, ")") {
		return nil, false
	}
	params := sig[open+1 : len(sig)-1]
	var args abi.Arguments
	if strings.TrimSpace(params) != "" {
		for _, t := range splitTopLevel(params) {
			ty, err := abi.NewType(strings.TrimSpace(t), "", nil)
			if err != nil {
				return nil, false
			}
			args = append(args, abi.Argument{Type: ty})
		}
	}
	vals, err := args.Unpack(data[4:])
	if err != nil {
		return nil, false
	}
	return vals, true
}

func argsFromMethod(m *abi.Method, values []interface{}) []Arg {
	out := make([]Arg, 0, len(m.Inputs))
	for i, in := range m.Inputs {
		var val string
		if i < len(values) {
			val = formatValue(values[i])
		}
		out = append(out, Arg{Name: in.Name, Type: in.Type.String(), Value: val})
	}
	return out
}

func argsFromSig(sig string, values []interface{}) []Arg {
	inner := sig[strings.IndexByte(sig, '(')+1 : len(sig)-1]
	var types []string
	if strings.TrimSpace(inner) != "" {
		types = splitTopLevel(inner)
	}
	out := make([]Arg, 0, len(values))
	for i, v := range values {
		t := ""
		if i < len(types) {
			t = strings.TrimSpace(types[i])
		}
		out = append(out, Arg{Type: t, Value: formatValue(v)})
	}
	return out
}

func methodName(sig string) string {
	if i := strings.IndexByte(sig, '('); i >= 0 {
		return sig[:i]
	}
	return sig
}

// sigString renders a method's canonical signature with named params for
// display, e.g. "approve(address spender, uint256 amount)".
func sigString(m *abi.Method) string {
	parts := make([]string, len(m.Inputs))
	for i, in := range m.Inputs {
		if in.Name != "" {
			parts[i] = in.Type.String() + " " + in.Name
		} else {
			parts[i] = in.Type.String()
		}
	}
	return m.RawName + "(" + strings.Join(parts, ", ") + ")"
}

// splitTopLevel splits a parameter list on commas that are not nested inside
// parentheses or brackets.
func splitTopLevel(s string) []string {
	var out []string
	depth := 0
	start := 0
	for i, c := range s {
		switch c {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}
