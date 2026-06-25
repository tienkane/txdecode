// Package decode turns transaction calldata into a human-readable call tree and
// flags dangerous operations. It resolves function selectors via a verified
// Etherscan ABI when available, a built-in ABI of well-known functions, or the
// 4byte directory, and recurses into batch wrappers (multicall, Multicall3).
package decode

// Source records how a call's function was identified.
type Source string

const (
	SourceEtherscan Source = "etherscan-abi" // verified contract ABI
	SourceBuiltin   Source = "builtin"       // bundled ABI of well-known functions
	SourceFourByte  Source = "4byte"         // 4byte.directory (heuristic)
	SourceUnknown   Source = "unknown"       // selector not resolved
)

// RiskLevel ranks a flagged operation.
type RiskLevel string

const (
	RiskInfo   RiskLevel = "info"
	RiskWarn   RiskLevel = "warn"
	RiskDanger RiskLevel = "danger"
)

var riskRank = map[RiskLevel]int{RiskInfo: 1, RiskWarn: 2, RiskDanger: 3}

// Risk is a flagged property of a decoded call.
type Risk struct {
	Level  RiskLevel `json:"level"`
	Title  string    `json:"title"`
	Detail string    `json:"detail,omitempty"`
}

// Arg is one decoded function argument.
type Arg struct {
	Name  string `json:"name,omitempty"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Call is a decoded function call, possibly with nested calls (batch wrappers).
type Call struct {
	To        string  `json:"to,omitempty"`
	Selector  string  `json:"selector,omitempty"`
	Method    string  `json:"method,omitempty"`
	Signature string  `json:"signature,omitempty"`
	Source    Source  `json:"source"`
	Args      []Arg   `json:"args,omitempty"`
	Risks     []Risk  `json:"risks,omitempty"`
	Inner     []*Call `json:"inner,omitempty"`
	Raw       string  `json:"raw,omitempty"`  // raw calldata when unresolved
	Note      string  `json:"note,omitempty"` // decode caveat, if any
}

// HighestRisk returns the worst risk level across this call and its descendants.
func (c *Call) HighestRisk() RiskLevel {
	worst := RiskLevel("")
	for _, r := range c.Risks {
		if riskRank[r.Level] > riskRank[worst] {
			worst = r.Level
		}
	}
	for _, in := range c.Inner {
		if w := in.HighestRisk(); riskRank[w] > riskRank[worst] {
			worst = w
		}
	}
	return worst
}
