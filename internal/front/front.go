package front

import (
	"fmt"
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
	"strings"
	"unicode/utf8"
)

type source struct {
	path, text           string
	offset, line, column int
}

func (s *source) span(pos int) ir.Span {
	// Normal lowering requests spans in source order.
	if s.line == 0 || pos < s.offset {
		s.offset, s.line, s.column = 0, 1, 1
	}
	line, col := s.line, s.column
	var prev rune
	if s.offset > 0 {
		prev = rune(s.text[s.offset-1])
	}
	for _, r := range s.text[s.offset:pos] {
		switch r {
		case '\n', '\r', '\u2028', '\u2029':
			if r != '\n' || prev != '\r' {
				line++
			}
			col = 1
		default:
			col++
			if r > 0xffff {
				col++
			}
		}
		prev = r
	}
	s.offset, s.line, s.column = pos, line, col
	return ir.Span{Path: s.path, Line: line, Column: col}
}
func (s *source) fail(pos int, msg string) error {
	a := s.span(pos)
	return fmt.Errorf("%s:%d:%d: %s", s.path, a.Line, a.Column, msg)
}
func (s *source) parse() ([]*shim.Node, error) {
	if !utf8.ValidString(s.text) {
		return nil, s.fail(0, "invalid UTF-8")
	}
	nodes, pos, msg := shim.Parse(s.text)
	if msg != "" {
		return nil, s.fail(pos, "syntax error: "+msg)
	}
	return nodes, nil
}
func Parse(path, text string) error { _, e := (&source{path: path, text: text}).parse(); return e }
func Lower(path, text string) (ir.Program, error) {
	s := source{path: path, text: text}
	nodes, e := s.parse()
	if e != nil {
		return nil, e
	}
	return s.stringsOnly(nodes, false)
}
func (s *source) stringsOnly(nodes []*shim.Node, ignoreDebugger bool) (ir.Program, error) {
	text := s.text
	shadow, localString := false, false
	for _, n := range nodes {
		localString = localString || shim.Shadows(n, "String")
		if shim.Shadows(n, "console") {
			shadow = true
		}
	}
	var p ir.Program
	bindings := map[string]binding{}
	var next ir.ValueID
	for _, n := range nodes {
		if ignoreDebugger && n.Kind == shim.Debugger {
			continue
		}
		start := shim.Start(text, n)
		origin := s.span(start)
		if n.Kind == shim.Variable {
			name, init := shim.Const(n)
			if name == nil {
				return nil, s.fail(start, "expected one const object or alias")
			}
			if _, ok := bindings[name.Text()]; ok {
				return nil, s.fail(start, "duplicate binding "+name.Text())
			}
			switch init.Kind {
			case shim.Identifier:
				b, ok := bindings[init.Text()]
				if !ok {
					return nil, s.fail(shim.Start(text, init), "unknown name "+init.Text())
				}
				bindings[name.Text()] = b
			case shim.Object:
				key, val := shim.Field(init)
				if key == nil || val.Kind != shim.String {
					return nil, s.fail(shim.Start(text, init), "expected one string field")
				}
				obj := next
				next += 2
				bindings[name.Text()] = binding{obj, key.Text()}
				p = append(p, ir.NewObject{Span: s.span(shim.Start(text, init)), ID: obj}, ir.String{Span: s.span(shim.Start(text, val)), ID: obj + 1, Text: val.Text()}, ir.Set{Span: origin, Object: obj, Key: key.Text(), Value: obj + 1})
			default:
				return nil, s.fail(shim.Start(text, init), "unsupported initializer")
			}
			continue
		}
		if n.Kind != shim.Statement {
			word := "empty"
			if fields := strings.Fields(text[start:n.End()]); len(fields) > 0 && fields[0] != ";" {
				word = fields[0]
			}
			return nil, s.fail(start, "unsupported statement: "+strings.TrimSuffix(word, ";"))
		}
		call := shim.Unwrap(n.Expression())
		if call.Kind == shim.Assignment {
			left, right := shim.Assign(call)
			if left == nil || right.Kind != shim.String {
				return nil, s.fail(start, "expected field assignment of a string")
			}
			b, e := s.field(left, bindings)
			if e != nil {
				return nil, e
			}
			p = append(p, ir.String{Span: s.span(shim.Start(text, right)), ID: next, Text: right.Text()}, ir.Set{Span: origin, Object: b.id, Key: b.key, Value: next})
			next++
			continue
		}
		if call.Kind != shim.Call || call.QuestionDotToken() != nil || len(call.TypeArguments()) != 0 {
			return nil, s.fail(start, "expected direct console.log call")
		}
		prop := shim.Unwrap(call.Expression())
		if prop.Kind != shim.Property || prop.QuestionDotToken() != nil || !shim.Named(prop.Name(), "log") || !shim.Named(shim.Unwrap(prop.Expression()), "console") {
			return nil, s.fail(start, "unsupported callee: expected console.log")
		}
		if shadow {
			return nil, s.fail(start, "uninitialized local console")
		}
		if len(call.Arguments()) != 1 {
			return nil, s.fail(start, "unsupported argument count: expected one")
		}
		arg := call.Arguments()[0]
		lit := shim.Unwrap(arg)
		pos := shim.Start(text, arg)
		switch lit.Kind {
		case shim.TaggedTemplate:
			token := shim.RawTemplate(lit)
			if token == nil || localString {
				return nil, s.fail(pos, "unsupported tagged template")
			}
			raw := text[shim.Start(text, token)+1 : token.End()-1]
			raw = strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
			p = append(p, ir.String{Span: s.span(pos), ID: next, Text: raw})
		case shim.String:
			p = append(p, ir.String{Span: s.span(pos), ID: next, Text: lit.Text()})
		case shim.Property:
			b, e := s.field(lit, bindings)
			if e != nil {
				return nil, e
			}
			p = append(p, ir.Get{Span: s.span(pos), ID: next, Object: b.id, Key: b.key})
		default:
			return nil, s.fail(pos, "expected string literal or field")
		}
		p = append(p, ir.LogLine{Span: origin, Value: next})
		next++
	}
	// Lone UTF-16 surrogates require the tagged runtime's display conversion.
	for _, op := range p {
		if lit, ok := op.(ir.String); ok && !utf8.ValidString(lit.Text) {
			return nil, s.fail(0, "string requires UTF-16 output conversion")
		}
	}
	return p, nil
}

type binding struct {
	id  ir.ValueID
	key string
}

func (s *source) field(n *shim.Node, bindings map[string]binding) (binding, error) {
	if n.Kind != shim.Property || n.QuestionDotToken() != nil || n.Name().Kind != shim.Identifier {
		return binding{}, s.fail(shim.Start(s.text, n), "expected direct field access")
	}
	receiver := shim.Unwrap(n.Expression())
	if receiver.Kind != shim.Identifier {
		return binding{}, s.fail(shim.Start(s.text, receiver), "expected object name")
	}
	b, ok := bindings[receiver.Text()]
	if !ok {
		return binding{}, s.fail(shim.Start(s.text, receiver), "unknown name "+receiver.Text())
	}
	if b.key != n.Name().Text() {
		return binding{}, s.fail(shim.Start(s.text, n.Name()), "unknown field "+n.Name().Text())
	}
	return b, nil
}
