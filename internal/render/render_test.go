package render

import (
	"strings"
	"testing"

	"github.com/tienkane/txdecode/internal/decode"
)

func sampleResult() *decode.Result {
	return &decode.Result{
		Kind:  "calldata",
		Chain: "ethereum",
		Call: &decode.Call{
			Method:    "approve",
			Signature: "approve(address spender, uint256 amount)",
			Source:    decode.SourceBuiltin,
			Args: []decode.Arg{
				{Name: "spender", Type: "address", Value: "0x1111111254EEB25477B68fb85Ed929f73A960582"},
				{Name: "amount", Type: "uint256", Value: "Unlimited (2^256-1)"},
			},
			Risks: []decode.Risk{{Level: decode.RiskDanger, Title: "Unlimited token approval", Detail: "all of it"}},
		},
	}
}

func TestTextRendersRiskAndArgs(t *testing.T) {
	out := Text(sampleResult())
	for _, want := range []string{"DANGER", "approve(address spender", "Unlimited", "Unlimited token approval"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestStripANSI(t *testing.T) {
	out := Text(sampleResult())
	stripped := StripANSI(out)
	if strings.Contains(stripped, "\x1b") {
		t.Error("StripANSI left an escape byte")
	}
	if !strings.Contains(stripped, "DANGER") {
		t.Error("StripANSI removed visible text")
	}
}
