package decode

import (
	"reflect"

	"github.com/ethereum/go-ethereum/common"
)

// innerCall is one sub-call extracted from a batch wrapper.
type innerCall struct {
	To   string
	Data []byte
}

// extractInner returns the sub-calls a batch wrapper dispatches, so the decoder
// can recurse into them. fallbackTo is the wrapper's own target, used for
// wrappers (multicall) whose sub-calls hit the same contract.
func extractInner(selector, fallbackTo string, values []interface{}) []innerCall {
	switch selector {
	case selMulticall: // multicall(bytes[])
		if len(values) >= 1 {
			return bytesArrayInner(values[0], fallbackTo)
		}
	case selMulticallDeadline: // multicall(uint256,bytes[])
		if len(values) >= 2 {
			return bytesArrayInner(values[1], fallbackTo)
		}
	case selAggregate, selAggregate3: // (address,[bool,]bytes)[]
		if len(values) >= 1 {
			return tupleSliceInner(values[0], fallbackTo)
		}
	case selTryAggregate: // tryAggregate(bool,(address,bytes)[])
		if len(values) >= 2 {
			return tupleSliceInner(values[1], fallbackTo)
		}
	}
	return nil
}

// bytesArrayInner pulls sub-calldata from a [][]byte argument; all sub-calls
// target the wrapper's own contract.
func bytesArrayInner(v interface{}, to string) []innerCall {
	arr, ok := v.([][]byte)
	if !ok {
		return nil
	}
	out := make([]innerCall, 0, len(arr))
	for _, d := range arr {
		out = append(out, innerCall{To: to, Data: d})
	}
	return out
}

// tupleSliceInner pulls (target, callData) pairs from a slice of Multicall-style
// tuples. go-ethereum names the struct fields after the ABI's tuple components
// (Target/CallData on canonical Multicall3, but a custom verified ABI may name
// them anything), so fields are matched by TYPE — the first address field is the
// target, the first bytes field is the calldata — rather than by name.
func tupleSliceInner(v interface{}, fallbackTo string) []innerCall {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return nil
	}
	var out []innerCall
	for i := 0; i < rv.Len(); i++ {
		el := rv.Index(i)
		if el.Kind() != reflect.Struct {
			continue
		}
		to := fallbackTo
		var data []byte
		gotAddr, gotData := false, false
		for j := 0; j < el.NumField(); j++ {
			switch f := el.Field(j).Interface().(type) {
			case common.Address:
				if !gotAddr {
					to = f.Hex()
					gotAddr = true
				}
			case []byte:
				if !gotData {
					data = f
					gotData = true
				}
			}
		}
		out = append(out, innerCall{To: to, Data: data})
	}
	return out
}
