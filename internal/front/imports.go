package front

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// A nil export is ambiguous between distinct star re-exports.
type exports map[string]*cell

// A named back edge reserves the local name until its immutable export
// is initialized. Closures retain the importing scope, so a later call
// observes the resolved binding. Early reads still fail before emission.
type pendingImport struct {
	scope *scope
	src   *source
	node  *shim.Node
	name  shim.ImportName
}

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
	if e := c.enterScope(nodes, nil, false, true); e != nil {
		return nil, e
	}
	if c.nodeCJS {
		if explicitESModule(src.path) {
			return nil, c.fail(0, "Node CJS profile does not accept an explicit ES module")
		}
		for _, n := range nodes {
			if n.Kind == shim.Import || n.Kind == shim.Export || shim.Exported(n) {
				c.esmJobs = true
				break
			}
		}
	}
	result, stars := exports{}, exports{}
	var local []shim.ImportName
	// Imports and re-exports both schedule dependencies in source order.
	for _, n := range nodes {
		switch n.Kind {
		case shim.Import:
			if e := c.link(n); e != nil {
				return nil, e
			}
		case shim.Export:
			list, ok := shim.Exports(n)
			if !ok {
				return nil, c.fail(c.at(n), "unsupported export")
			}
			if list.TypeOnly {
				continue
			}
			if list.Path == "" {
				local = append(local, list.Names...)
				continue
			}
			_, deps, e := c.dependency(n, list.Path)
			if e != nil {
				return nil, e
			}
			if list.Star {
				for _, key := range slices.Sorted(maps.Keys(deps)) {
					binding := deps[key]
					if key == "default" {
						continue
					}
					if binding != nil && binding.moduleLet {
						return nil, c.fail(c.at(n), "unsupported star re-export of mutable module binding "+key)
					}
					if prior, exists := stars[key]; exists && prior != binding {
						stars[key] = nil
					} else {
						stars[key] = binding
					}
				}
			}
			for _, name := range list.Names {
				b := deps[name.Remote]
				if b == nil {
					return nil, c.fail(c.at(n), "missing or ambiguous export "+name.Remote)
				}
				if result[name.Local] != nil {
					return nil, c.fail(c.at(n), "duplicate export "+name.Local)
				}
				result[name.Local] = b
			}
		}
	}
	for _, n := range nodes {
		if shim.Ambient(n) || n.Kind == shim.Import || n.Kind == shim.Export {
			continue
		}
		if e := c.statement(n); e != nil {
			return nil, e
		}
		var name *shim.Node
		switch n.Kind {
		case shim.Enum, shim.Class, shim.Function, shim.Namespace:
			name = n.Name()
		case shim.Variable:
			name, _ = shim.Const(n)
			if name == nil {
				name = shim.ModuleLet(n)
			}
		}
		if name != nil && shim.Exported(n) {
			binding := c.names[name.Text()]
			if prior := result[name.Text()]; prior != nil && prior != binding {
				return nil, c.fail(c.at(n), "duplicate export "+name.Text())
			}
			result[name.Text()] = binding
			// Later statements in this very module can call an imported
			// closure that reads this export before module completion.
			for _, link := range c.pending[id] {
				if link.name.Remote == name.Text() && !binding.moduleLet {
					link.scope.names[link.name.Local] = result[name.Text()]
				}
			}
		}
	}
	for _, name := range local {
		b := c.names[name.Remote]
		if b == nil || b.mutable && !b.moduleLet || result[name.Local] != nil {
			return nil, c.fail(0, "unsupported local export "+name.Remote)
		}
		result[name.Local] = b
	}
	for key, b := range stars {
		if result[key] == nil {
			result[key] = b
		}
	}
	for _, link := range c.pending[id] {
		if link.name.Namespace {
			// Materialize once all star exports have been resolved.
			c.source = link.src
			namespace, e := c.namespace(link.node, id, result)
			if e != nil {
				return nil, e
			}
			link.scope.names[link.name.Local] = namespace
			c.source = src
			continue
		}
		b := result[link.name.Remote]
		if b != nil && b.moduleLet {
			return nil, link.src.fail(shim.Start(link.src.text, link.node), "unsupported cyclic mutable module binding "+link.name.Remote)
		}
		if b == nil || b.mutable {
			return nil, link.src.fail(shim.Start(link.src.text, link.node), "missing or ambiguous cycle export "+link.name.Remote)
		}
		link.scope.names[link.name.Local] = b
	}
	delete(c.pending, id)
	c.modules[id] = result
	return result, nil
}

func (c *compiler) dependency(n *shim.Node, path string) (string, exports, error) {
	at := c.span(c.at(n))
	id, e := ModuleID(c.path, path, at.Line, at.Column)
	if e != nil {
		return "", nil, e
	}
	if filepath.Ext(id) != ".ts" {
		return "", nil, c.fail(c.at(n), "unsupported module extension")
	}
	if deps, loaded := c.modules[id]; loaded {
		if deps == nil && n.Kind != shim.Import {
			return "", nil, c.fail(c.at(n), "unsupported module cycle: "+path)
		}
		return id, deps, nil
	}
	b, e := os.ReadFile(id)
	if e != nil {
		return "", nil, e
	}
	src := &source{path: id, text: string(b)}
	nodes, e := src.parse()
	if e != nil {
		return "", nil, e
	}
	deps, e := c.module(src, nodes)
	return id, deps, e
}

// Only immutable exports are admitted. Materialize a single namespace
// object per resolved file with a deterministic field order.
func (c *compiler) namespace(n *shim.Node, id string, deps exports) (*cell, error) {
	keys := slices.Sorted(maps.Keys(deps))
	for _, key := range keys {
		if b := deps[key]; b != nil && b.moduleLet {
			return nil, c.fail(c.at(n), "unsupported module namespace with mutable export "+key)
		}
	}
	if cached := c.namespaces[id]; cached != nil {
		return cached, nil
	}
	obj := c.apply(n, ir.Plain)
	obj.namespace = true
	obj.fields = map[string]value{}
	obj.identity = new(int)
	for _, key := range keys {
		b := deps[key]
		if b == nil {
			continue
		}
		obj.fields[key] = b.current
		c.apply(n, ir.Write, obj, c.textValue(n, key), b.current)
	}
	c.namespaces[id] = &cell{current: obj}
	return c.namespaces[id], nil
}

func (c *compiler) link(n *shim.Node) error {
	path, names, ok := shim.Imports(n)
	if !ok {
		return c.fail(c.at(n), "unsupported import")
	}
	if path == "" && names == nil {
		return nil
	}
	var deps exports
	var id string
	if strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../") {
		var e error
		id, deps, e = c.dependency(n, path)
		if e == nil && deps == nil && len(names) == 0 {
			return c.fail(c.at(n), "unsupported side-effect cycle: "+path)
		}
		if e != nil {
			return e
		}
	} else {
		if len(names) == 0 {
			return c.fail(c.at(n), "unsupported package "+path)
		}
		deps = exports{}
		for _, name := range names {
			if name.Namespace || path+"#"+name.Remote != c.keyAdapter {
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
		if c.importNames == nil {
			c.importNames = map[string]bool{}
		}
		c.importNames[name.Local] = true
		if deps == nil {
			c.names[name.Local] = nil
			if c.pending == nil {
				c.pending = map[string][]pendingImport{}
			}
			c.pending[id] = append(c.pending[id], pendingImport{c.scope, c.source, n, name})
			continue
		}
		b := deps[name.Remote]
		if name.Namespace {
			var e error
			b, e = c.namespace(n, id, deps)
			if e != nil {
				return e
			}
		}
		if b == nil {
			return c.fail(c.at(n), "missing or ambiguous export "+name.Remote+" from "+path)
		}
		c.names[name.Local] = b
	}
	return nil
}

// Match the actual lexical binding, not a pending import in the same
// source file that a local variable or parameter shadows.
func (c *compiler) pendingName(name string) (string, shim.ImportName, bool) {
	for scope := c.scope; scope != nil; scope = scope.parent {
		if _, declared := scope.names[name]; !declared {
			continue
		}
		for module, links := range c.pending {
			for _, link := range links {
				if link.scope == scope && link.name.Local == name {
					return module, link.name, true
				}
			}
		}
		break
	}
	return "", shim.ImportName{}, false
}
