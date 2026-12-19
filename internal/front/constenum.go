package front

import (
	"os"
	"path/filepath"

	"github.com/microsoft/typescript-go/tsnative"
)

type enumSource struct {
	src   *source
	nodes []*shim.Node
}

type enumExport struct {
	module, name string
}

type enumBinding struct {
	origin enumExport
	src    *source
	node   *shim.Node
}

// Resolve only a direct member read of an imported const enum when the
// importing scope is still waiting for its module cycle. Ordinary runtime
// bindings, bare enum objects, and ambiguous re-exports are not read early.
func (c *compiler) cyclicConstMember(n *shim.Node) (value, bool, error) {
	if n.QuestionDotToken() != nil {
		return value{}, false, nil
	}
	receiver := shim.Unwrap(n.Expression())
	if receiver.Kind != shim.Identifier {
		return value{}, false, nil
	}
	name := receiver.Text()
	for scope := c.scope; scope != nil; scope = scope.parent {
		binding, exists := scope.names[name]
		if !exists {
			continue
		}
		if binding != nil {
			return value{}, false, nil
		}
		for module, links := range c.pending {
			for _, link := range links {
				if link.scope == scope && link.name.Local == name && !link.name.Namespace {
					b, found := c.findExportOrigin(enumExport{module, link.name.Remote}, map[enumExport]bool{})
					if !found || b.node == nil {
						return value{}, false, nil
					}
					old := c.source
					c.source = b.src
					defer func() { c.source = old }()
					var prior value
					for i, item := range b.node.AsEnumDeclaration().Members.Nodes {
						v, err := c.enumValue(item, i, prior)
						if err != nil {
							return value{}, true, err
						}
						if item.Name().Text() == n.Name().Text() {
							return v, true, nil
						}
						prior = v
					}
					return value{}, false, nil
				}
			}
		}
		return value{}, false, nil
	}
	return value{}, false, nil
}

func (c *compiler) readEnumSource(module string) enumSource {
	if c.enumSource == nil {
		c.enumSource = make(map[string]enumSource)
	}
	if cached, ok := c.enumSource[module]; ok {
		return cached
	}
	var parsed enumSource
	if raw, err := os.ReadFile(module); err == nil {
		src := &source{path: module, text: string(raw)}
		if nodes, err := src.parse(); err == nil {
			parsed = enumSource{src, nodes}
		}
	}
	c.enumSource[module] = parsed
	return parsed
}

// A found binding without an origin is unresolved or ambiguous. An
// origin records identity, not readiness; runtime lookups separately
// require that the origin has finished evaluating.
func (c *compiler) findExportOrigin(key enumExport, visiting map[enumExport]bool) (enumBinding, bool) {
	if visiting[key] {
		return enumBinding{}, false
	}
	if len(visiting) >= 256 {
		return enumBinding{}, true
	}
	visiting[key] = true
	defer delete(visiting, key)
	file := c.readEnumSource(key.module)
	if file.src == nil {
		return enumBinding{}, true
	}
	locals := map[string]enumBinding{}
	exports := map[string]enumBinding{}
	for _, item := range file.nodes {
		if shim.Ambient(item) {
			continue
		}
		var name *shim.Node
		switch item.Kind {
		case shim.Enum, shim.Class, shim.Function, shim.Namespace:
			name = item.Name()
		case shim.Variable:
			name, _, _ = shim.Local(item, true)
		}
		if name == nil {
			continue
		}
		binding := enumBinding{origin: enumExport{key.module, name.Text()}}
		if shim.ConstEnum(item) {
			binding.src, binding.node = file.src, item
		}
		locals[name.Text()] = binding
		if shim.Exported(item) {
			exports[name.Text()] = binding
		}
	}
	if binding, ok := exports[key.name]; ok {
		return binding, true
	}
	var stars []string
	for _, item := range file.nodes {
		if item.Kind != shim.Export {
			continue
		}
		list, ok := shim.Exports(item)
		if !ok {
			return enumBinding{}, true
		}
		if list.TypeOnly {
			continue
		}
		for _, name := range list.Names {
			if name.Local != key.name {
				continue
			}
			if list.Path == "" {
				binding := locals[name.Remote]
				if binding.origin.module != "" {
					// Only the alias need be exposed in the completed
					// export map; its cell still describes the local.
					binding.origin = key
				}
				return binding, true
			}
			if target, ok := enumModule(key.module, list.Path); ok {
				if binding, found := c.findExportOrigin(enumExport{target, name.Remote}, visiting); found {
					return binding, true
				}
			}
			return enumBinding{}, true
		}
		if list.Star {
			stars = append(stars, list.Path)
		}
	}
	var out enumBinding
	var found bool
	for _, star := range stars {
		target, ok := enumModule(key.module, star)
		if !ok {
			return enumBinding{}, true
		}
		binding, present := c.findExportOrigin(enumExport{target, key.name}, visiting)
		if !present {
			continue
		}
		if binding.origin.module == "" || found && out.origin != binding.origin {
			return enumBinding{}, true
		}
		out, found = binding, true
	}
	return out, found
}

func enumModule(importer, spec string) (string, bool) {
	path, err := ModuleID(importer, spec, 1, 1)
	return path, err == nil && filepath.Ext(path) == ".ts"
}
