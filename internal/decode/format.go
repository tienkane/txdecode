package decode

import (
	"fmt"
	"math/big"
	"reflect"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/common"

	"github.com/tienkane/txdecode/internal/text"
)

// maxUint256 is type(uint256).max — the canonical "unlimited" sentinel.
var maxUint256 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

// effectivelyUnlimited is 2^255; an approval at or above it is treated as
// unlimited regardless of the exact sentinel a dapp used.
var effectivelyUnlimited = new(big.Int).Lsh(big.NewInt(1), 255)

// isUnlimited reports whether an allowance amount is effectively infinite.
func isUnlimited(v *big.Int) bool {
	return v != nil && v.Cmp(effectivelyUnlimited) >= 0
}

// formatValue renders a decoded ABI value for display. Strings are sanitised
// because they originate from untrusted calldata.
func formatValue(v interface{}) string {
	switch x := v.(type) {
	case common.Address:
		return x.Hex()
	case *big.Int:
		return formatBigInt(x)
	case bool:
		return strconv.FormatBool(x)
	case string:
		return strconv.Quote(text.Sanitize(x))
	case []byte:
		return formatBytes(x)
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return groupThousands(strconv.FormatUint(rv.Uint(), 10))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Array:
		if rv.Type().Elem().Kind() == reflect.Uint8 { // bytesN
			b := make([]byte, rv.Len())
			reflect.Copy(reflect.ValueOf(b), rv)
			return formatBytes(b)
		}
		return formatList(rv)
	case reflect.Slice:
		return formatList(rv)
	case reflect.Struct:
		return formatStruct(rv)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatBigInt(x *big.Int) string {
	if x == nil {
		return "0"
	}
	if x.Cmp(maxUint256) == 0 {
		return "Unlimited (2^256-1)"
	}
	return groupThousands(x.String())
}

func formatBytes(b []byte) string {
	if len(b) == 0 {
		return "0x"
	}
	const showHead = 16 // bytes
	if len(b) <= 32 {
		return "0x" + hexstr(b)
	}
	return fmt.Sprintf("0x%s… (%d bytes)", hexstr(b[:showHead]), len(b))
}

func formatList(rv reflect.Value) string {
	n := rv.Len()
	parts := make([]string, 0, n)
	const maxShow = 8
	for i := 0; i < n && i < maxShow; i++ {
		parts = append(parts, formatValue(rv.Index(i).Interface()))
	}
	if n > maxShow {
		parts = append(parts, fmt.Sprintf("… (%d total)", n))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func formatStruct(rv reflect.Value) string {
	t := rv.Type()
	parts := make([]string, 0, rv.NumField())
	for i := 0; i < rv.NumField(); i++ {
		parts = append(parts, fmt.Sprintf("%s: %s", t.Field(i).Name, formatValue(rv.Field(i).Interface())))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

const hexdigits = "0123456789abcdef"

func hexstr(b []byte) string {
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[i*2] = hexdigits[c>>4]
		out[i*2+1] = hexdigits[c&0x0f]
	}
	return string(out)
}

// groupThousands inserts commas into a (possibly signed) integer string.
func groupThousands(s string) string {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	n := len(s)
	if n <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	lead := n % 3
	if lead > 0 {
		b.WriteString(s[:lead])
		if n > lead {
			b.WriteByte(',')
		}
	}
	for i := lead; i < n; i += 3 {
		b.WriteString(s[i : i+3])
		if i+3 < n {
			b.WriteByte(',')
		}
	}
	return b.String()
}
