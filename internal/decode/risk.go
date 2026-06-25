package decode

import "math/big"

// assessRisk flags dangerous operations by selector, inspecting decoded argument
// values where the danger depends on them (an unlimited approve, an enabling
// setApprovalForAll). Selectors not listed here carry no inherent risk flag.
func assessRisk(selector string, values []interface{}) []Risk {
	switch selector {
	case selApprove:
		if amt, ok := bigArg(values, 1); ok {
			if amt.Sign() == 0 {
				return []Risk{{RiskInfo, "Revoke approval", "Sets this token allowance to zero."}}
			}
			if isUnlimited(amt) {
				return []Risk{{RiskDanger, "Unlimited token approval", "The spender can move ALL of this token from the owner — now and in the future."}}
			}
		}
		return []Risk{{RiskWarn, "Token approval", "Grants the spender permission to move this token up to the given amount."}}
	case selIncreaseAllowance:
		return []Risk{{RiskWarn, "Allowance increase", "Raises an existing token allowance for the spender."}}
	case selSetApprovalForAll:
		if approved, ok := boolArg(values, 1); ok && approved {
			return []Risk{{RiskDanger, "Approval for ALL NFTs", "Grants the operator control of EVERY NFT you own in this collection."}}
		}
		return []Risk{{RiskInfo, "Revoke approval-for-all", "Removes an operator's collection-wide NFT approval."}}
	case selPermit:
		return []Risk{{RiskWarn, "Gasless approval (permit)", "An off-chain signature authorises a token allowance without a separate approve transaction."}}
	case selTransferOwnership:
		return []Risk{{RiskWarn, "Ownership transfer", "Hands control of the contract to a new owner."}}
	case selRenounceOwner:
		return []Risk{{RiskWarn, "Ownership renounced", "Permanently removes the contract's owner."}}
	case selUpgradeTo, selUpgradeToAndCall:
		return []Risk{{RiskDanger, "Proxy implementation upgrade", "Replaces the contract's implementation — its code and behaviour change."}}
	}
	return nil
}

func bigArg(values []interface{}, i int) (*big.Int, bool) {
	if i < 0 || i >= len(values) {
		return nil, false
	}
	v, ok := values[i].(*big.Int)
	return v, ok
}

func boolArg(values []interface{}, i int) (bool, bool) {
	if i < 0 || i >= len(values) {
		return false, false
	}
	v, ok := values[i].(bool)
	return v, ok
}
