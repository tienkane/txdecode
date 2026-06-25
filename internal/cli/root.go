// Package cli wires the cobra command and turns flags into a decode.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"github.com/tienkane/txdecode/internal/chains"
	"github.com/tienkane/txdecode/internal/decode"
	"github.com/tienkane/txdecode/internal/render"
)

var (
	flagChain    string
	flagTo       string
	flagEtherKey string
	flagRPC      string
	flagJSON     bool
	flagCalldata bool
)

var rootCmd = &cobra.Command{
	Use:   "txdecode <tx-hash | 0x-calldata>",
	Short: "Decode a transaction's calldata and flag dangerous operations",
	Long: `txdecode turns an Ethereum transaction's calldata into a human-readable call
tree and flags dangerous operations — unlimited approvals, setApprovalForAll,
permits, ownership transfers and proxy upgrades — before you sign.

Give it a transaction hash (fetched over a public RPC, no key needed) or a raw
0x calldata blob. An Etherscan API key is optional: with one, verified contract
ABIs give exact parameter names; without one, it falls back to a bundled ABI of
well-known functions and the 4byte directory. It is read-only and never signs.`,
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	Example: `  txdecode 0x2f1c... --chain ethereum
  txdecode 0x095ea7b3000000000000000000000000...   # raw calldata
  txdecode --json 0x2f1c... | jq '.call.risks'
  txdecode --to 0xA0b8...eB48 0x095ea7b3...          # calldata + ABI lookup`,
	RunE: func(cmd *cobra.Command, args []string) error {
		chain, ok := chains.Lookup(flagChain)
		if !ok {
			return fmt.Errorf("unknown chain %q (supported: %s)", flagChain, chains.NamesCSV())
		}
		res, err := decode.Decode(cmd.Context(), args[0], decode.Options{
			Chain:         chain,
			EtherscanKey:  flagEtherKey,
			RPCURL:        flagRPC,
			To:            flagTo,
			ForceCalldata: flagCalldata,
		})
		if err != nil {
			return err
		}
		if flagJSON {
			data, err := render.JSON(res)
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}
		out := render.Text(res)
		if !colorEnabled(os.Stdout) {
			out = render.StripANSI(out)
		}
		fmt.Println(out)
		return nil
	},
}

// colorEnabled reports whether to emit ANSI colour: honoured only for a real
// terminal and when NO_COLOR is unset.
func colorEnabled(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// Execute runs the root command.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func init() {
	f := rootCmd.Flags()
	f.StringVar(&flagChain, "chain", "ethereum", "chain to use ("+chains.NamesCSV()+")")
	f.StringVar(&flagTo, "to", "", "target contract address for raw-calldata mode (enables verified-ABI lookup)")
	f.StringVar(&flagEtherKey, "etherscan-key", os.Getenv("ETHERSCAN_API_KEY"), "optional Etherscan V2 API key for verified ABIs [env: ETHERSCAN_API_KEY]")
	f.StringVar(&flagRPC, "rpc", os.Getenv("TXDECODE_RPC_URL"), "RPC endpoint to fetch transactions [env: TXDECODE_RPC_URL]")
	f.BoolVar(&flagJSON, "json", false, "output JSON instead of a report")
	f.BoolVar(&flagCalldata, "calldata", false, "treat the input as raw calldata even if it looks like a tx hash")

	rootCmd.AddCommand(versionCmd)

	// Enable the --version flag (alongside the `version` subcommand).
	rootCmd.Version = version
	rootCmd.SetVersionTemplate("{{.Name}} {{.Version}} (commit " + commit + ", built " + date + ")\n")
}
