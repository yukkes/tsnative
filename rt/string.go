package rt

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// The parser uses CESU-8 for lone UTF-16 surrogates. Keep those units
// lossless until concatenation creates a pair or output requires UTF-8.
func jsRune(s string) (rune, int) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		return 0xd000 | rune(s[1]&63)<<6 | rune(s[2]&63), 3
	}
	return utf8.DecodeRuneInString(s)
}
func concat(a, b string) string {
	if len(a) >= 3 && len(b) >= 3 && a[len(a)-3] == 0xed && b[0] == 0xed {
		hi, _ := jsRune(a[len(a)-3:])
		lo, _ := jsRune(b)
		if r := utf16.DecodeRune(hi, lo); r != utf8.RuneError {
			return a[:len(a)-3] + string(r) + b[3:]
		}
	}
	return a + b
}
func displayText(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var out strings.Builder
	for len(s) > 0 {
		r, n := jsRune(s)
		out.WriteRune(r)
		s = s[n:]
	}
	return out.String()
}
func units(s string) []uint16 {
	var out []uint16
	for len(s) > 0 {
		r, n := jsRune(s)
		s = s[n:]
		if r > 0xffff {
			hi, lo := utf16.EncodeRune(r)
			out = append(out, uint16(hi), uint16(lo))
		} else {
			out = append(out, uint16(r))
		}
	}
	return out
}
