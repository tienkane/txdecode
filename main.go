// Command txdecode decodes an Ethereum transaction's calldata into a
// human-readable call tree and flags dangerous operations (unlimited approvals,
// setApprovalForAll, permits, ownership transfers, proxy upgrades). Give it a
// transaction hash or a raw 0x calldata blob. It is read-only and never signs.
package main

import "github.com/tienkane/txdecode/internal/cli"

func main() {
	cli.Execute()
}
