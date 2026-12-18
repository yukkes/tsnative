package front

import (
	"fmt"
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
	"os"
	"path/filepath"
	"strings"
)

type exports map[string]*cell

// A nil record denotes an active initializer. Reusing a completed record
// preserves both initialization order and the identities of exported values.
func (c *compiler) module(src *source, nodes []*shim.Node) (exports, error) {
	id, e := filepath.Abs(src.path)
	if e != nil {
		return nil, e
	}
	c.modules[id] = nil
	old, env := c.source, c.scope
	c.source = src
	defer func() { c.source, c.scope = old, env }()
	if e := c.enter(nodes, nil); e != nil {
		return nil, e
	}
	for _, n := range nodes {
		if n.Kind == shim.Import {
			if e := c.link(n); e != nil {
				return nil, e
			}
		}
	}
	result := exports{}
	for _, n := range nodes {
		if n.Kind == shim.Import {
			continue
		}
		if e := c.statement(n); e != nil {
			return nil, e
		}
		if n.Kind == shim.Function && shim.Exported(n) {
			result[n.Name().Text()] = c.names[n.Name().Text()]
		}
		if n.Kind == shim.Variable && shim.Exported(n) {
			name, _ := shim.Const(n)
			result[name.Text()] = c.names[name.Text()]
		}
	}
	c.modules[id] = result
	return result, nil
}

func (c *compiler) link(n *shim.Node) error {
	path, names, ok := shim.Imports(n)
	if !ok {
		return c.fail(c.at(n), "unsupported import")
	}
	var deps exports
	if strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../") {
		at := c.span(c.at(n))
		id, e := ModuleID(c.path, path, at.Line, at.Column)
		if e != nil {
			return e
		}
		if filepath.Ext(id) != ".ts" {
			return c.fail(c.at(n), "unsupported module extension")
		}
		var loaded bool
		deps, loaded = c.modules[id]
		if loaded && deps == nil {
			return c.fail(c.at(n), "unsupported module cycle: "+path)
		}
		if !loaded {
			b, e := os.ReadFile(id)
			if e != nil {
				return e
			}
			src := &source{path: id, text: string(b)}
			nodes, e := src.parse()
			if e != nil {
				return e
			}
			deps, e = c.module(src, nodes)
			if e != nil {
				return e
			}
		}
	} else {
		if len(names) == 0 {
			return c.fail(c.at(n), "unsupported package "+path)
		}
		deps = exports{}
		for _, name := range names {
			if path+"#"+name.Remote != c.keyAdapter {
				return c.fail(c.at(n), fmt.Sprintf("unsupported import %q from %q", name.Remote, path))
			}
			v := c.apply(n, ir.FunctionToken)
			v.keyAdapter = true
			deps[name.Remote] = &cell{current: v}
		}
	}
	for _, name := range names {
		if _, exists := c.names[name.Local]; exists {
			return c.fail(c.at(n), "duplicate binding "+name.Local)
		}
		b := deps[name.Remote]
		if b == nil {
			return c.fail(c.at(n), "missing export "+name.Remote+" from "+path)
		}
		c.names[name.Local] = b
	}
	return nil
}
