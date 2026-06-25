package text

import "testing"

func TestSanitize(t *testing.T) {
	esc := string(rune(0x1b)) // ANSI escape introducer
	c1 := string(rune(0x9b))  // C1 CSI
	rlo := string(rune(0x202e))
	zwsp := string(rune(0x200b))

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "approve(address,uint256)", "approve(address,uint256)"},
		{"trim", "  foo()  ", "foo()"},
		{"strip C0/ESC", "evil" + esc + "[2J", "evil[2J"},
		{"strip C1 CSI", "ab" + c1 + "2J", "ab2J"},
		{"strip bidi override", "good" + rlo + "EVIL", "goodEVIL"},
		{"strip zero-width", "a" + zwsp + "b", "ab"},
		{"keep unicode letters", "Café", "Café"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sanitize(tt.in); got != tt.want {
				t.Errorf("Sanitize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
