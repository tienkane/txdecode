// Package render presents a decoded call tree as a colourised, human-readable
// report or as JSON.
package render

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/tienkane/txdecode/internal/decode"
)

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

// StripANSI removes SGR colour codes, for non-TTY output (pipes, NO_COLOR).
func StripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

var (
	danger   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	warn     = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	info     = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	dim      = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	method   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	argName  = lipgloss.NewStyle().Foreground(lipgloss.Color("248"))
	titleSty = lipgloss.NewStyle().Bold(true)
	okSty    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
)

// Text renders the result as a colourised report.
func Text(res *decode.Result) string {
	var b strings.Builder

	if res == nil || res.Call == nil {
		return dim.Render("(nothing to decode)")
	}

	// Header.
	switch res.Kind {
	case "transaction":
		b.WriteString(titleSty.Render("transaction") + " " + dim.Render(res.Hash) + dim.Render("  on "+res.Chain) + "\n")
		if res.From != "" {
			b.WriteString(dim.Render("from  ") + res.From + "\n")
		}
		if res.To != "" {
			b.WriteString(dim.Render("to    ") + res.To + "\n")
		}
		if res.Value != "" && res.Value != "0" {
			b.WriteString(dim.Render("value ") + res.Value + " wei\n")
		}
	default:
		b.WriteString(titleSty.Render("calldata") + dim.Render("  on "+res.Chain) + "\n")
		if res.To != "" {
			b.WriteString(dim.Render("to    ") + res.To + "\n")
		}
	}

	// One-line verdict.
	b.WriteString("\n" + verdict(res.Call) + "\n\n")

	// Call tree.
	renderCall(&b, res.Call, 0)
	return strings.TrimRight(b.String(), "\n")
}

func verdict(c *decode.Call) string {
	switch c.HighestRisk() {
	case decode.RiskDanger:
		return danger.Render("⚠ DANGER") + " — this transaction can move your assets or change contract control. Review every line."
	case decode.RiskWarn:
		return warn.Render("⚠ CAUTION") + " — this transaction grants a permission. Check the spender and amount."
	default:
		return okSty.Render("· No high-risk operation detected") + dim.Render(" (not a safety guarantee — unknown calls are not assessed)")
	}
}

func renderCall(b *strings.Builder, c *decode.Call, depth int) {
	indent := strings.Repeat("  ", depth)

	// Header line: badge + signature/selector + source.
	header := indent
	if badge := riskBadge(c); badge != "" {
		header += badge + " "
	}
	if c.Method != "" {
		header += method.Render(c.Signature)
	} else if c.Selector != "" {
		header += method.Render(c.Selector) + dim.Render(" (unresolved)")
	} else {
		header += dim.Render("(no call)")
	}
	header += "  " + sourceTag(c.Source)
	b.WriteString(header + "\n")

	if c.Note != "" {
		b.WriteString(indent + "  " + dim.Render(c.Note) + "\n")
	}

	// Arguments, names aligned.
	width := 0
	for _, a := range c.Args {
		if n := len(argLabel(a)); n > width {
			width = n
		}
	}
	for _, a := range c.Args {
		label := argLabel(a)
		b.WriteString(indent + "  " + argName.Render(pad(label, width)) + "  " + a.Value + "\n")
	}

	// Risk details.
	for _, r := range c.Risks {
		sty := styleFor(r.Level)
		line := indent + "  " + sty.Render("⚠ "+r.Title)
		if r.Detail != "" {
			line += dim.Render(" — " + r.Detail)
		}
		b.WriteString(line + "\n")
	}

	// Raw, only for unresolved calls.
	if c.Method == "" && c.Raw != "" {
		b.WriteString(indent + "  " + dim.Render("raw "+truncate(c.Raw, 74)) + "\n")
	}

	for _, in := range c.Inner {
		renderCall(b, in, depth+1)
	}
}

func argLabel(a decode.Arg) string {
	if a.Name != "" {
		return a.Name
	}
	return a.Type
}

func riskBadge(c *decode.Call) string {
	worst := decode.RiskLevel("")
	for _, r := range c.Risks {
		worst = maxLevel(worst, r.Level)
	}
	switch worst {
	case decode.RiskDanger:
		return danger.Render("⚠")
	case decode.RiskWarn:
		return warn.Render("⚠")
	default:
		return ""
	}
}

func styleFor(l decode.RiskLevel) lipgloss.Style {
	switch l {
	case decode.RiskDanger:
		return danger
	case decode.RiskWarn:
		return warn
	default:
		return info
	}
}

func maxLevel(a, b decode.RiskLevel) decode.RiskLevel {
	rank := map[decode.RiskLevel]int{"": 0, decode.RiskInfo: 1, decode.RiskWarn: 2, decode.RiskDanger: 3}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func sourceTag(s decode.Source) string {
	switch s {
	case decode.SourceEtherscan:
		return dim.Render("(verified ABI)")
	case decode.SourceBuiltin:
		return dim.Render("(known)")
	case decode.SourceFourByte:
		return dim.Render("(4byte ~guess)")
	default:
		return dim.Render("(unknown)")
	}
}

func pad(s string, w int) string {
	if len(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-len(s))
}

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	return string(r[:w-1]) + "…"
}
