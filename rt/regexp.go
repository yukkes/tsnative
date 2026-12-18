package rt

import (
	"regexp"
	"unicode/utf8"
)

type regexpState struct {
	pattern *regexp.Regexp
	global  bool
	offset  int
}

func NewRegexp(pattern, flags Value) Value {
	v := Plain()
	v.object.re = &regexpState{pattern: regexp.MustCompile(pattern.text), global: flags.text == "g"}
	return v
}
func RegexpIndex(v Value) Value { return Number(float64(v.object.re.offset)) }
func RegexpTest(v, input Value) Value {
	re := v.object.re
	// Each rune represents one UTF-16 unit. Reserve supplementary runes
	// for surrogates, which cannot occur as literal pattern characters.
	u := units(input.primitiveString())
	text := make([]rune, len(u))
	for i, x := range u {
		text[i] = rune(x)
		if x >= 0xd800 && x <= 0xdfff {
			text[i] += 0x10000
		}
	}
	if re.offset > len(text) {
		re.offset = 0
		return Boolean(false)
	}
	suffix := string(text[re.offset:])
	loc := re.pattern.FindStringIndex(suffix)
	if re.global {
		if loc == nil {
			re.offset = 0
		} else {
			re.offset += utf8.RuneCountInString(suffix[:loc[1]])
		}
	}
	return Boolean(loc != nil)
}
