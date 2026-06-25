package decode

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

func mustDecodeHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hexutil.Decode(s)
	if err != nil {
		t.Fatalf("hex %q: %v", s, err)
	}
	return b
}

var (
	erc20ABI = mustParseABI(`[{"type":"function","name":"approve","inputs":[{"name":"s","type":"address"},{"name":"a","type":"uint256"}]}]`)
	maxU256  = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
)

func packApprove(t *testing.T, spender common.Address, amount *big.Int) []byte {
	t.Helper()
	data, err := erc20ABI.Pack("approve", spender, amount)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestResolveApproveUnlimited(t *testing.T) {
	r := newResolver(nil, nil)
	data := packApprove(t, common.HexToAddress("0x1111111254EEB25477B68fb85Ed929f73A960582"), maxU256)
	call := r.resolveCall(context.Background(), "", data, 0)

	if call.Method != "approve" || call.Source != SourceBuiltin {
		t.Fatalf("method=%q source=%q", call.Method, call.Source)
	}
	if len(call.Args) != 2 || !strings.Contains(call.Args[1].Value, "Unlimited") {
		t.Fatalf("args = %+v", call.Args)
	}
	if len(call.Risks) != 1 || call.Risks[0].Level != RiskDanger {
		t.Fatalf("risks = %+v", call.Risks)
	}
}

func TestResolveApproveFiniteAndZero(t *testing.T) {
	r := newResolver(nil, nil)
	sp := common.HexToAddress("0x7a250d5630B4cF539739dF2C5dAcb4c659F2488D")

	finite := r.resolveCall(context.Background(), "", packApprove(t, sp, big.NewInt(1000)), 0)
	if len(finite.Risks) != 1 || finite.Risks[0].Level != RiskWarn {
		t.Errorf("finite approve risk = %+v, want warn", finite.Risks)
	}

	zero := r.resolveCall(context.Background(), "", packApprove(t, sp, big.NewInt(0)), 0)
	if len(zero.Risks) != 1 || zero.Risks[0].Level != RiskInfo {
		t.Errorf("zero approve risk = %+v, want info (revoke)", zero.Risks)
	}
}

func TestResolveSetApprovalForAll(t *testing.T) {
	r := newResolver(nil, nil)
	// setApprovalForAll(0xabc..def, true)
	data := mustDecodeHex(t, "0xa22cb465000000000000000000000000abc0000000000000000000000000000000000def0000000000000000000000000000000000000000000000000000000000000001")
	call := r.resolveCall(context.Background(), "", data, 0)
	if call.Method != "setApprovalForAll" {
		t.Fatalf("method=%q", call.Method)
	}
	if len(call.Risks) != 1 || call.Risks[0].Level != RiskDanger {
		t.Fatalf("risks = %+v, want danger", call.Risks)
	}
}

func TestResolveUnknownSelector(t *testing.T) {
	r := newResolver(nil, nil) // no 4byte -> unresolved
	data := mustDecodeHex(t, "0xdeadbeef0000000000000000000000000000000000000000000000000000000000000001")
	call := r.resolveCall(context.Background(), "", data, 0)
	if call.Method != "" || call.Source != SourceUnknown {
		t.Fatalf("method=%q source=%q, want unresolved", call.Method, call.Source)
	}
	if call.Raw == "" {
		t.Error("unresolved call should carry raw calldata")
	}
}

func TestNestedMulticallRecursesAndPropagatesRisk(t *testing.T) {
	mc := mustParseABI(`[{"type":"function","name":"multicall","inputs":[{"name":"data","type":"bytes[]"}]}]`)
	danger := packApprove(t, common.HexToAddress("0x1111111254EEB25477B68fb85Ed929f73A960582"), maxU256)
	finite := packApprove(t, common.HexToAddress("0x7a250d5630B4cF539739dF2C5dAcb4c659F2488D"), big.NewInt(1000000))
	mcData, err := mc.Pack("multicall", [][]byte{danger, finite})
	if err != nil {
		t.Fatal(err)
	}

	call := newResolver(nil, nil).resolveCall(context.Background(), "0xTokenContract", mcData, 0)
	if call.Method != "multicall" {
		t.Fatalf("method=%q", call.Method)
	}
	if len(call.Inner) != 2 {
		t.Fatalf("got %d inner calls, want 2", len(call.Inner))
	}
	if call.Inner[0].HighestRisk() != RiskDanger || call.Inner[1].HighestRisk() != RiskWarn {
		t.Errorf("inner risks = %v / %v", call.Inner[0].HighestRisk(), call.Inner[1].HighestRisk())
	}
	if call.HighestRisk() != RiskDanger {
		t.Errorf("root HighestRisk = %v, want danger (propagated from inner)", call.HighestRisk())
	}
}

func TestDecodeBySig(t *testing.T) {
	data := packApprove(t, common.HexToAddress("0x1111111254EEB25477B68fb85Ed929f73A960582"), big.NewInt(5))
	vals, ok := decodeBySig("approve(address,uint256)", data)
	if !ok || len(vals) != 2 {
		t.Fatalf("decodeBySig ok=%v vals=%v", ok, vals)
	}
	// An unparseable type is rejected (this also filters most collision spam).
	if _, ok := decodeBySig("foo(definitelynotatype)", data); ok {
		t.Error("decodeBySig should reject an unparseable type")
	}
}

func TestIsTxHashAndEnsure0x(t *testing.T) {
	if !isTxHash("0x" + strings.Repeat("a", 64)) {
		t.Error("64-hex should be a tx hash")
	}
	if isTxHash("0x" + strings.Repeat("a", 40)) {
		t.Error("40-hex (address) is not a tx hash")
	}
	if isTxHash("0x095ea7b3") {
		t.Error("selector is not a tx hash")
	}
	if ensure0x("095ea7b3") != "0x095ea7b3" || ensure0x("0X095ea7b3") != "0x095ea7b3" {
		t.Error("ensure0x normalisation failed")
	}
}

func TestFormatBigInt(t *testing.T) {
	if got := formatBigInt(maxU256); got != "Unlimited (2^256-1)" {
		t.Errorf("max = %q", got)
	}
	if got := formatBigInt(big.NewInt(1234567)); got != "1,234,567" {
		t.Errorf("grouping = %q", got)
	}
}

func TestFormatValueBytes32(t *testing.T) {
	var b32 [32]byte
	b32[31] = 0xff
	got := formatValue(b32)
	if !strings.HasPrefix(got, "0x") || len(got) != 66 {
		t.Errorf("bytes32 = %q", got)
	}
}

func TestTupleSliceInnerByType(t *testing.T) {
	addr := common.HexToAddress("0x1111111254EEB25477B68fb85Ed929f73A960582")

	// Non-standard component names (To/Data, not Target/CallData) — the case
	// that silently broke with hardcoded field-name lookup.
	type nonStd struct {
		To   common.Address
		Data []byte
	}
	got := tupleSliceInner([]nonStd{{addr, []byte{0xde, 0xad}}}, "0xfallback")
	if len(got) != 1 || got[0].To != addr.Hex() || len(got[0].Data) != 2 {
		t.Fatalf("non-standard names not extracted by type: %+v", got)
	}

	// Canonical Multicall3 tuple still works.
	type c3 struct {
		Target       common.Address
		AllowFailure bool
		CallData     []byte
	}
	got2 := tupleSliceInner([]c3{{addr, true, []byte{0x01}}}, "0xfallback")
	if len(got2) != 1 || got2[0].To != addr.Hex() || len(got2[0].Data) != 1 {
		t.Fatalf("canonical tuple extraction failed: %+v", got2)
	}
}

var _ = abi.JSON
