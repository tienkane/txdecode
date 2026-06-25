package decode

import (
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

// builtinABIJSON covers the security-relevant ERC-20/721 functions, ownership
// and proxy-admin functions, and the common batch wrappers. Decoding these from
// the bundled ABI means txdecode names them precisely with zero configuration —
// no API key, no 4byte round-trip — and handles their tuple arguments, which
// the flat 4byte path cannot.
const builtinABIJSON = `[
  {"type":"function","name":"approve","inputs":[{"name":"spender","type":"address"},{"name":"amount","type":"uint256"}]},
  {"type":"function","name":"increaseAllowance","inputs":[{"name":"spender","type":"address"},{"name":"addedValue","type":"uint256"}]},
  {"type":"function","name":"setApprovalForAll","inputs":[{"name":"operator","type":"address"},{"name":"approved","type":"bool"}]},
  {"type":"function","name":"transfer","inputs":[{"name":"to","type":"address"},{"name":"amount","type":"uint256"}]},
  {"type":"function","name":"transferFrom","inputs":[{"name":"from","type":"address"},{"name":"to","type":"address"},{"name":"amount","type":"uint256"}]},
  {"type":"function","name":"permit","inputs":[{"name":"owner","type":"address"},{"name":"spender","type":"address"},{"name":"value","type":"uint256"},{"name":"deadline","type":"uint256"},{"name":"v","type":"uint8"},{"name":"r","type":"bytes32"},{"name":"s","type":"bytes32"}]},
  {"type":"function","name":"transferOwnership","inputs":[{"name":"newOwner","type":"address"}]},
  {"type":"function","name":"renounceOwnership","inputs":[]},
  {"type":"function","name":"upgradeTo","inputs":[{"name":"newImplementation","type":"address"}]},
  {"type":"function","name":"upgradeToAndCall","inputs":[{"name":"newImplementation","type":"address"},{"name":"data","type":"bytes"}]},
  {"type":"function","name":"multicall","inputs":[{"name":"data","type":"bytes[]"}]},
  {"type":"function","name":"multicall","inputs":[{"name":"deadline","type":"uint256"},{"name":"data","type":"bytes[]"}]},
  {"type":"function","name":"aggregate","inputs":[{"name":"calls","type":"tuple[]","components":[{"name":"target","type":"address"},{"name":"callData","type":"bytes"}]}]},
  {"type":"function","name":"aggregate3","inputs":[{"name":"calls","type":"tuple[]","components":[{"name":"target","type":"address"},{"name":"allowFailure","type":"bool"},{"name":"callData","type":"bytes"}]}]},
  {"type":"function","name":"tryAggregate","inputs":[{"name":"requireSuccess","type":"bool"},{"name":"calls","type":"tuple[]","components":[{"name":"target","type":"address"},{"name":"callData","type":"bytes"}]}]}
]`

var builtinABI = mustParseABI(builtinABIJSON)

func mustParseABI(s string) abi.ABI {
	parsed, err := abi.JSON(strings.NewReader(s))
	if err != nil {
		panic("decode: invalid builtin ABI: " + err.Error())
	}
	return parsed
}

// Selectors for the functions that drive risk flags and wrapper recursion.
const (
	selApprove           = "0x095ea7b3"
	selIncreaseAllowance = "0x39509351"
	selSetApprovalForAll = "0xa22cb465"
	selTransfer          = "0xa9059cbb"
	selTransferFrom      = "0x23b872dd"
	selPermit            = "0xd505accf"
	selTransferOwnership = "0xf2fde38b"
	selRenounceOwner     = "0x715018a6"
	selUpgradeTo         = "0x3659cfe6"
	selUpgradeToAndCall  = "0x4f1ef286"

	selMulticall         = "0xac9650d8" // multicall(bytes[])
	selMulticallDeadline = "0x5ae401dc" // multicall(uint256,bytes[])
	selAggregate         = "0x252dba42" // aggregate((address,bytes)[])
	selAggregate3        = "0x82ad56cb" // aggregate3((address,bool,bytes)[])
	selTryAggregate      = "0xbce38bd7" // tryAggregate(bool,(address,bytes)[])
)
