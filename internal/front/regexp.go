package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ECMA-262 WhiteSpace plus LineTerminator, not RE2's ASCII shorthand
// or Unicode White_Space. All members are single UTF-16 code units.
const jsRegexpSpace = `\x{0009}-\x{000d}\x{0020}\x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// Translate a conservative subset of non-Unicode JavaScript patterns.
// Captures are not observed by .test. Anchors require a zero search origin.
func pattern(raw, flags string) (string, bool) {
	fold := flags == "i"
	var out, class strings.Builder
	inClass := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		target := &out
		if inClass {
			target = &class
		}
		switch ch {
		case '\\':
			i++
			if i >= len(raw) {
				return "", false
			}
			ch = raw[i]
			if ch == 's' {
				if inClass {
					// Non-Unicode JS has legacy class-escape range
					// endpoint rules. Do not accidentally turn one into
					// an RE2 range by inlining its code point set.
					if i >= 2 && raw[i-2] == '-' || i+1 < len(raw) && raw[i+1] == '-' {
						return "", false
					}
					target.WriteString(jsRegexpSpace)
				} else {
					target.WriteString("[" + jsRegexpSpace + "]")
				}
				continue
			}
			if ch == 'u' {
				if i+5 > len(raw) {
					return "", false
				}
				hex := raw[i+1 : i+5]
				u, e := strconv.ParseUint(hex, 16, 16)
				if e != nil || u >= 0xd800 && u <= 0xdfff || fold && u >= utf8.RuneSelf {
					return "", false
				}
				if fold && !inClass && asciiPeer(rune(u)) != rune(u) {
					foldedLiteral(target, rune(u))
				} else {
					target.WriteString("\\x{" + hex + "}")
				}
				i += 4
				continue
			}
			if !strings.ContainsRune("dDwWnrt/\\-[]^$.()*+?{}|", rune(ch)) {
				return "", false
			}
			target.WriteByte('\\')
			target.WriteByte(ch)
		case '[':
			if inClass {
				return "", false
			}
			inClass = true
		case ']':
			if !inClass {
				return "", false
			}
			if fold {
				s, ok := foldedClass(class.String())
				if !ok {
					return "", false
				}
				out.WriteString(s)
			} else {
				out.WriteByte('[')
				out.WriteString(class.String())
				out.WriteByte(']')
			}
			class.Reset()
			inClass = false
		case '^', '$':
			if !inClass && flags == "g" {
				return "", false
			}
			target.WriteByte(ch)
		case '.':
			if !inClass {
				return "", false
			}
			target.WriteByte(ch)
		case '(':
			if !inClass && strings.HasPrefix(raw[i:], "(?") {
				if !strings.HasPrefix(raw[i:], "(?:") {
					return "", false
				}
				i += 2
			}
			target.WriteByte(ch)
		default:
			if ch >= utf8.RuneSelf {
				return "", false
			}
			if fold && !inClass {
				foldedLiteral(target, rune(ch))
			} else {
				target.WriteByte(ch)
			}
		}
	}
	if inClass {
		return "", false
	}
	s := out.String()
	_, e := regexp.Compile(s)
	return s, e == nil
}

func asciiPeer(r rune) rune {
	switch {
	case 'a' <= r && r <= 'z':
		return r - 'a' + 'A'
	case 'A' <= r && r <= 'Z':
		return r - 'A' + 'a'
	default:
		return r
	}
}

func foldedLiteral(out *strings.Builder, r rune) {
	other := asciiPeer(r)
	if other == r {
		out.WriteRune(r)
		return
	}
	out.WriteByte('[')
	out.WriteRune(r)
	out.WriteRune(other)
	out.WriteByte(']')
}

// Fold the positive class first and preserve its negation afterward. Go's
// Unicode fold is not suitable: a non-u JS pattern /k/i does not match K.
func foldedClass(body string) (string, bool) {
	body, negated := strings.CutPrefix(body, "^")
	if body == "" {
		return "", false
	}
	class, err := syntax.Parse("["+body+"]", syntax.Perl)
	if err != nil {
		return "", false
	}
	var ranges []rune
	switch class.Op {
	case syntax.OpLiteral:
		if len(class.Rune) != 1 {
			return "", false
		}
		ranges = []rune{class.Rune[0], class.Rune[0]}
	case syntax.OpCharClass:
		ranges = class.Rune
	case syntax.OpAnyChar:
		ranges = []rune{0, utf8.MaxRune}
	case syntax.OpAnyCharNotNL:
		ranges = []rune{0, '\n' - 1, '\n' + 1, utf8.MaxRune}
	default:
		return "", false
	}
	contains := func(r rune) bool {
		for i := 0; i < len(ranges); i += 2 {
			if ranges[i] <= r && r <= ranges[i+1] {
				return true
			}
		}
		return false
	}
	var out strings.Builder
	out.WriteByte('[')
	if negated {
		out.WriteByte('^')
	}
	writeRune := func(r rune) {
		out.WriteString("\\x{" + strconv.FormatInt(int64(r), 16) + "}")
	}
	writeRange := func(lo, hi rune) {
		writeRune(lo)
		if lo != hi {
			out.WriteByte('-')
			writeRune(hi)
		}
	}
	matches := func(r rune) bool { return contains(r) || contains(asciiPeer(r)) }
	for lo := rune(0); lo < utf8.RuneSelf; {
		if !matches(lo) {
			lo++
			continue
		}
		hi := lo
		for hi+1 < utf8.RuneSelf && matches(hi+1) {
			hi++
		}
		writeRange(lo, hi)
		lo = hi + 1
	}
	for i := 0; i < len(ranges); i += 2 {
		if hi := ranges[i+1]; hi >= utf8.RuneSelf {
			writeRange(max(ranges[i], utf8.RuneSelf), hi)
		}
	}
	out.WriteByte(']')
	return out.String(), true
}

func (c *compiler) regexpLiteral(n *shim.Node) (value, error) {
	raw := c.text[c.at(n):n.End()]
	end := strings.LastIndexByte(raw, '/')
	if end <= 0 {
		return value{}, c.fail(c.at(n), "unsupported regexp flags")
	}
	flags := raw[end+1:]
	if flags != "" && flags != "g" && flags != "i" {
		return value{}, c.fail(c.at(n), "unsupported regexp flags")
	}
	s, ok := pattern(raw[1:end], flags)
	if !ok {
		return value{}, c.fail(c.at(n), "unsupported regexp pattern")
	}
	v := c.apply(n, ir.NewRegexp, c.textValue(n, s), c.textValue(n, raw[end+1:]))
	v.regexp = true
	v.fields = map[string]value{}
	v.identity = new(int)
	return v, nil
}
