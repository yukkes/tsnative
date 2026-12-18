package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
	"regexp"
	"strconv"
	"strings"
)

// Translate a conservative subset of non-Unicode JavaScript patterns.
// Anchors and word boundaries need context before a global search offset.
func pattern(raw string) (string, bool) {
	var out strings.Builder
	inClass := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		switch ch {
		case '\\':
			i++
			if i >= len(raw) {
				return "", false
			}
			if raw[i] == 'u' {
				if i+5 > len(raw) {
					return "", false
				}
				hex := raw[i+1 : i+5]
				u, e := strconv.ParseUint(hex, 16, 16)
				if e != nil || u >= 0xd800 && u <= 0xdfff {
					return "", false
				}
				out.WriteString("\\x{" + hex + "}")
				i += 4
				continue
			}
			if !strings.ContainsRune(`dDwWnrt/\-[]^$.()*+?{}|`, rune(raw[i])) {
				return "", false
			}
			out.WriteByte(ch)
			ch = raw[i]
		case '[':
			if inClass {
				return "", false
			}
			inClass = true
		case ']':
			if !inClass {
				return "", false
			}
			inClass = false
		case '^', '$', '.':
			if !inClass {
				return "", false
			}
		case '(':
			if !inClass && strings.HasPrefix(raw[i:], "(?") {
				return "", false
			}
		default:
			if ch >= 128 {
				return "", false
			}
		}
		out.WriteByte(ch)
	}
	s := out.String()
	_, e := regexp.Compile(s)
	return s, e == nil
}
func (c *compiler) regexpLiteral(n *shim.Node) (value, error) {
	raw := c.text[c.at(n):n.End()]
	end := strings.LastIndexByte(raw, '/')
	if end <= 0 || (raw[end+1:] != "" && raw[end+1:] != "g") {
		return value{}, c.fail(c.at(n), "unsupported regexp flags")
	}
	s, ok := pattern(raw[1:end])
	if !ok {
		return value{}, c.fail(c.at(n), "unsupported regexp pattern")
	}
	v := c.apply(n, ir.NewRegexp, c.textValue(n, s), c.textValue(n, raw[end+1:]))
	v.regexp = true
	v.fields = map[string]value{}
	v.identity = new(int)
	return v, nil
}
