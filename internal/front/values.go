package front

import (
	"errors"
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
	"maps"
	"strconv"
	"strings"
)

// Compile retains the smaller string-only representation when every
// operation qualifies. Otherwise lower the whole tree using tagged values.
func Compile(path, text string) (ir.Program, error) {
	return CompileWithAdapter(path, text, "")
}

// CompileWithAdapter accepts an explicit package#export mapping to the
// offline own-key enumeration adapter. An empty mapping disables packages.
func CompileWithAdapter(path, text, keyAdapter string) (ir.Program, error) {
	return CompileWithOptions(path, text, CompileOptions{KeyAdapter: keyAdapter})
}

// CompileOptions supplies explicit compile-time policy for one program.
type CompileOptions struct {
	KeyAdapter string
	// IgnoreDebugger omits debugger statements for execution without a
	// JavaScript inspector. The default rejects them.
	IgnoreDebugger bool
	// NodeCJS enables only implemented CommonJS host operations.
	NodeCJS bool
}

func CompileWithOptions(path, text string, options CompileOptions) (ir.Program, error) {
	s := source{path: path, text: text}
	if options.NodeCJS && explicitESModule(path) {
		return nil, s.fail(0, "Node CJS profile does not accept an explicit ES module")
	}
	nodes, e := s.parse()
	if e != nil {
		return nil, e
	}
	if p, err := s.stringsOnly(nodes, options.IgnoreDebugger); err == nil {
		return p, nil
	}
	compile := func(catchReturn bool) (ir.Program, error) {
		c := compiler{source: &s, active: map[*shim.Node]bool{}, namespaces: map[string]*cell{}, modules: map[string]exports{}, keyAdapter: options.KeyAdapter, ignoreDebugger: options.IgnoreDebugger, nodeCJS: options.NodeCJS, enableCatchReturn: catchReturn}
		if _, e := c.module(&s, nodes); e != nil {
			return nil, e
		}
		if e := c.drain(); e != nil {
			return nil, e
		}
		return c.p, nil
	}
	p, e := compile(false)
	var needed *catchReturnNeeded
	if errors.As(e, &needed) {
		// The old path actually encountered an unsupported catch return.
		// Retry from a clean compiler; do not switch an already successful
		// activation merely because an unreachable branch contains a catch.
		return compile(true)
	}
	return p, e
}

type value struct {
	namespace       bool
	namespaceCells  map[string]*cell
	enum            bool
	getter          bool
	plainConstData  bool // no accessor or spread went into this object literal
	deletedOwnField bool // field-table tombstone, not an ordinary JS value
	class, proto    *class
	keyAdapter      bool
	fn              *closure
	undefined, null bool
	identity        *int
	id              ir.ValueID
	fields          map[string]value
	array, isString bool

	isMap      bool
	runtimeTag string
	scalar     bool
	regexp     bool
	nodeHost   nodeHostValue
}
type compiler struct {
	intrinsics        map[ir.Builtin]value
	receiver          *value
	home              *class
	staticSuper       bool
	loopDepth         int
	runtimeArmDepth   int
	tryDepth          int
	catchDepth        int
	catchReturn       *catchReturnRegion
	enableCatchReturn bool
	returnTarget      *returnRegion
	jobs              []job
	ticks             []job
	nodeCJS           bool
	esmJobs           bool
	keyAdapter        string
	ignoreDebugger    bool
	modules           map[string]exports
	pending           map[string][]pendingImport
	namespaces        map[string]*cell
	enumSource        map[string]enumSource
	*source
	*scope
	active map[*shim.Node]bool
	frames []sourceFrame
	p      ir.Program
}

func (c *compiler) at(n *shim.Node) int { return shim.Start(c.text, n) }
func (c *compiler) apply(n *shim.Node, op ir.Builtin, args ...value) value {
	id := ir.ValueID(len(c.p))
	ins := ir.Apply{Span: c.span(c.at(n)), Code: op, ID: id}
	for _, a := range args {
		ins.Args = append(ins.Args, a.id)
	}
	c.p = append(c.p, ins)
	return value{id: id, undefined: op == ir.Missing, null: op == ir.NullValue, isString: op == ir.TypeOf}
}
func (c *compiler) textValue(n *shim.Node, s string) value {
	id := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Apply{Span: c.span(c.at(n)), Code: ir.Text, ID: id, Literal: s})
	return value{id: id, isString: true}
}
func (c *compiler) statement(n *shim.Node) error {
	if shim.Ambient(n) {
		return nil
	}
	switch n.Kind {
	case shim.If, shim.Block, shim.For:
		done, e := c.sequence([]*shim.Node{n}, nil)
		if e == nil && done.kind != normal {
			return c.fail(c.at(n), "unsupported abrupt module completion")
		}
		return e
	case shim.Try:
		if n.AsTryStatement().CatchClause == nil {
			return c.fail(c.at(n), "unsupported statement: try")
		}
		return c.tryCatch(n, nil)
	case shim.Debugger:
		return c.debuggerStatement(n)
	case shim.Throw:
		return c.throwStatement(n)
	case shim.Enum:
		return c.enumeration(n)
	case shim.Class:
		return c.classDeclaration(n)
	case shim.Namespace:
		return c.runtimeNamespace(n)
	case shim.ForOf:
		if c.catchReturn != nil {
			return c.fail(c.at(n), "unsupported loop in catch-return activation")
		}
		return c.forOf(n)
	case shim.Function, shim.Interface, shim.TypeAlias:
		return nil
	case shim.Variable:
		if bindings, init, ok := c.localConstObject(n); ok {
			return c.bindConstObject(n, bindings, init)
		}
		name, init, mutable := shim.Local(n, c.scope.namespace)
		moduleLet := false
		if name == nil && c.scope.module {
			name = shim.ModuleLet(n)
			moduleLet = name != nil
			mutable = moduleLet
		}
		if name == nil {
			return c.fail(c.at(n), "unsupported declaration")
		}
		if c.names[name.Text()] != nil {
			return c.fail(c.at(name), "duplicate binding "+name.Text())
		}
		if init != nil && !mutable && !shim.Exported(n) && !c.scope.namespace && len(c.active) != 0 {
			if class, args, ok := c.errorConstructor(init); ok {
				err, e := c.lowerError(init, class, args)
				if e != nil {
					return e
				}
				err.created = c.traceOwner()
				c.names[name.Text()] = &cell{exception: &err}
				return nil
			}
		}
		var v value
		var e error
		if init == nil {
			v = c.apply(n, ir.Missing)
		} else {
			v, e = c.expr(init)
		}
		if e != nil {
			return e
		}
		b := &cell{current: v, mutable: mutable, moduleLet: moduleLet}
		if moduleLet {
			c.promoteSlot(n, b)
		}
		c.names[name.Text()] = b
		return nil
	case shim.Statement:
		x := shim.Unwrap(n.Expression())
		if x.Kind == shim.Postfix || x.Kind == shim.Prefix || x.Kind == shim.Delete || directCall(x) || x.Kind == shim.Assignment && x.AsBinaryExpression().OperatorToken.Kind == shim.Equals {
			_, e := c.expr(x)
			return e
		}
		return c.fail(c.at(x), "unsupported expression statement")
	default:
		word := strings.Fields(c.text[c.at(n):n.End()])[0]
		return c.fail(c.at(n), "unsupported statement: "+strings.TrimSuffix(word, ";"))
	}
}
func (c *compiler) debuggerStatement(n *shim.Node) error {
	if !c.ignoreDebugger {
		return c.fail(c.at(n), "unsupported statement: debugger")
	}
	return nil
}

func directCall(x *shim.Node) bool {
	return x.Kind == shim.Call && x.QuestionDotToken() == nil && len(x.TypeArguments()) == 0
}
func method(call *shim.Node, receiver, name string) bool {
	p := shim.Unwrap(call.Expression())
	return p.Kind == shim.Property && p.QuestionDotToken() == nil && shim.Named(p.Name(), name) && shim.Named(shim.Unwrap(p.Expression()), receiver)
}
func (c *compiler) expr(n *shim.Node) (value, error) {
	x := shim.Unwrap(n)
	switch x.Kind {
	case shim.Conditional:
		return c.conditionalValue(x)
	case shim.This:
		if c.receiver != nil {
			return *c.receiver, nil
		}
	case shim.New:
		if shim.Named(x.Expression(), "Map") && c.global("Map") {
			return c.newMap(x)
		}
		name := x.Expression()
		if name.Kind != shim.Identifier {
			break
		}
		b := c.lookup(name.Text())
		if b == nil || b.current.class == nil {
			break
		}
		return c.construct(x, b.current.class)
	case shim.Arrow:
		return c.function(x)
	case shim.TypeOf:
		if name, recognized, e := c.nodeTypeOf(x.Expression()); recognized {
			if e != nil {
				return value{}, e
			}
			return c.textValue(x, name), nil
		}
		if c.stackCaptureMember(x.Expression()) {
			return c.textValue(x, "function"), nil
		}
		v, e := c.expr(x.Expression())
		if e != nil {
			return value{}, e
		}
		if name := c.knownType(v); name != "" {
			return c.textValue(x, name), nil
		}
		return c.apply(x, ir.TypeOf, v), nil
	case shim.Template:
		t := x.AsTemplateExpression()
		out := c.textValue(t.Head, t.Head.Text())
		for _, node := range t.TemplateSpans.Nodes {
			span := node.AsTemplateSpan()
			v, e := c.expr(span.Expression)
			if e != nil {
				return value{}, e
			}
			_, primitive := c.primitiveTag(v)
			if v.fields != nil || v.fn != nil || v.class != nil || v.keyAdapter || v.nodeHost != noNodeHost ||
				c.runtimeArmDepth > 0 && !primitive {
				return value{}, c.fail(c.at(node), "unsupported template conversion")
			}
			out = c.apply(node, ir.Add, out, v)
			out = c.apply(node, ir.Add, out, c.textValue(span.Literal, span.Literal.Text()))
		}
		out.isString, out.runtimeTag = true, "string"
		return out, nil
	case shim.PlainTemplate, shim.String:
		return c.textValue(x, x.Text()), nil
	case shim.Regexp:
		return c.regexpLiteral(x)
	case shim.Numeric:
		return c.apply(x, ir.ToNumber, c.textValue(x, x.Text())), nil
	case shim.Assertion:
		return c.expr(x.Expression())
	case shim.True:
		return c.apply(x, ir.TrueValue), nil
	case shim.False:
		return c.apply(x, ir.FalseValue), nil
	case shim.Null:
		return c.apply(x, ir.NullValue), nil
	case shim.Identifier:
		if x.Text() == "undefined" && c.global("undefined") {
			return c.apply(x, ir.Missing), nil
		}
		if b := c.lookup(x.Text()); b != nil {
			if b.caught != nil {
				return value{}, c.fail(c.at(x), "unsupported escaped catch binding")
			}
			if b.exception != nil {
				return value{}, c.fail(c.at(x), "unsupported Error binding use outside direct throw")
			}
			return c.readCell(x, b), nil
		}
		if id, imported, pending := c.pendingName(x.Text()); pending {
			if !imported.Namespace {
				origin, found := c.findExportOrigin(enumExport{id, imported.Remote}, map[enumExport]bool{})
				if found && origin.origin.module != "" {
					// Consult the defining cell on every read, not a
					// snapshot of an unfinished facade's exports.
					b := c.modules[origin.origin.module][origin.origin.name]
					if b != nil && !b.mutable {
						return b.current, nil
					}
				}
			}
			return value{}, c.fail(c.at(x), "early read in module cycle: "+x.Text())
		}
		if c.nodeCJS && shim.Named(x, "performance") && c.global("performance") {
			return c.nodeAmbientPerformance(x), nil
		}
		return value{}, c.fail(c.at(x), "unknown name "+x.Text())
	case shim.Postfix:
		u := x.AsPostfixUnaryExpression()
		if u.Operator == shim.Increment {
			return c.increment(x, u.Operand, true)
		}
	case shim.Prefix:
		u := x.AsPrefixUnaryExpression()
		if u.Operator == shim.Increment {
			return c.increment(x, u.Operand, false)
		}
		if u.Operator == shim.Bang {
			b, e := c.condition(u.Operand)
			if e != nil {
				return value{}, e
			}
			if b {
				return c.apply(x, ir.FalseValue), nil
			}
			return c.apply(x, ir.TrueValue), nil
		}
		if u.Operator == shim.Minus {
			v, e := c.expr(u.Operand)
			if e != nil {
				return value{}, e
			}
			if v.fields == nil && v.nodeHost == noNodeHost {
				return c.apply(x, ir.Negate, v), nil
			}
		}
	case shim.Array:
		return c.arrayLiteral(x)
	case shim.Index:
		if x.QuestionDotToken() != nil {
			break
		}
		o, e := c.expr(x.Expression())
		if e != nil {
			return value{}, e
		}
		if !o.array && !o.enum {
			break
		}
		key, e := c.expr(x.AsElementAccessExpression().ArgumentExpression)
		if e != nil {
			return value{}, e
		}
		if key.fields != nil || key.nodeHost != noNodeHost {
			break
		}
		return c.apply(x, ir.Read, o, key), nil
	case shim.Delete:
		target := shim.Unwrap(x.Expression())
		if target.Kind != shim.Property || target.QuestionDotToken() != nil || target.Name().Kind != shim.Identifier {
			break
		}
		o, e := c.expr(target.Expression())
		if e != nil {
			return value{}, e
		}
		if o.fields == nil || o.array || o.isMap || o.regexp || o.namespace || o.namespaceCells != nil {
			break
		}
		key := target.Name().Text()
		if _, known := o.fields[key]; !known {
			break
		}
		o.fields[key] = value{deletedOwnField: true}
		return c.apply(x, ir.Delete, o, c.textValue(target, key)), nil
	case shim.Object:
		o := c.apply(x, ir.Plain)
		o.fields = map[string]value{}
		o.plainConstData = true
		o.identity = new(int)
		for _, prop := range x.AsObjectLiteralExpression().Properties.Nodes {
			if prop.Kind == shim.Method || prop.Kind == shim.Getter {
				if prop.Name().Kind != shim.Identifier {
					return value{}, c.fail(c.at(prop), "unsupported method key")
				}
				v, e := c.function(prop)
				if e != nil {
					return value{}, e
				}
				v.getter = prop.Kind == shim.Getter
				o.plainConstData = o.plainConstData && !v.getter
				key := prop.Name().Text()
				o.fields[key] = v
				c.apply(prop, ir.Write, o, c.textValue(prop, key), v)
				continue
			}
			if prop.Kind == shim.SpreadAssignment {
				o.plainConstData = false
				src, e := c.expr(prop.Expression())
				if e != nil {
					return value{}, e
				}
				if src.fields == nil || src.array {
					return value{}, c.fail(c.at(prop), "unsupported spread")
				}
				maps.Copy(o.fields, src.fields)
				c.apply(prop, ir.Spread, o, src)
				continue
			}
			if prop.Kind == shim.Shorthand {
				key := prop.Name().Text()
				v, e := c.expr(prop.Name())
				if e != nil {
					return value{}, e
				}
				c.apply(prop, ir.Write, o, c.textValue(prop, key), v)
				o.fields[key] = v
				continue
			}
			if prop.Kind != shim.FieldAssignment || (prop.Name().Kind != shim.Identifier && prop.Name().Kind != shim.Numeric && prop.Name().Kind != shim.String) || prop.Name().Text() == "__proto__" {
				return value{}, c.fail(c.at(prop), "unsupported property")
			}
			key := prop.Name().Text()
			v, e := c.expr(prop.AsPropertyAssignment().Initializer)
			if e != nil {
				return value{}, e
			}
			c.apply(prop, ir.Write, o, c.textValue(prop, key), v)
			o.fields[key] = v
		}
		return o, nil
	case shim.Property:
		if c.nodeAmbientPerformanceMember(x) {
			return c.nodeAmbientPerformance(x), nil
		}
		if c.caughtProperty(x) {
			id := ir.ValueID(len(c.p))
			c.p = append(c.p, ir.CaughtField{Span: c.span(c.at(x)), ID: id, Caught: *c.caughtBinding(x.Expression()), Name: x.Name().Text()})
			return scalarValue(id, "string"), nil
		}
		if c.nodeProcessProperty(x, "browser") {
			return c.apply(x, ir.Missing), nil
		}
		if err := c.lexicalError(x.Expression()); err != nil && x.QuestionDotToken() == nil && shim.Named(x.Name(), "stack") {
			if !err.captured {
				return value{}, c.fail(c.at(x), "unsupported uncaptured Error.stack")
			}
			return c.apply(x, ir.ErrorStack, c.textValue(x, err.name), value{id: err.message}, c.textValue(x, err.stack)), nil
		}
		if v, ok := c.prototypeFunction(x); ok {
			return v, nil
		}
		if x.Name().Kind != shim.Identifier {
			break
		}
		if shim.Unwrap(x.Expression()).Kind == shim.Super && c.staticSuper {
			if c.receiver == nil || c.home == nil || c.home.base == nil || x.QuestionDotToken() != nil {
				return value{}, c.fail(c.at(x), "invalid static super access")
			}
			return c.staticMember(x, c.home.base)
		}
		if v, ok, err := c.cyclicConstMember(x); ok || err != nil {
			return v, err
		}
		o, e := c.expr(x.Expression())
		if e != nil {
			return value{}, e
		}
		if x.QuestionDotToken() != nil && (o.undefined || o.null) {
			return c.apply(x, ir.Missing), nil
		}
		key := x.Name().Text()
		if x.QuestionDotToken() != nil && o.array {
			break
		}
		if key == "lastIndex" && o.regexp {
			return c.apply(x, ir.RegexpIndex, o), nil
		}
		if key == "size" && o.isMap {
			return c.apply(x, ir.MapSize, o), nil
		}
		if key == "length" && (o.array || o.isString) {
			return c.apply(x, ir.Length, o), nil
		}
		return c.member(x, o)
	case shim.Assignment:
		b := x.AsBinaryExpression()
		op := b.OperatorToken.Kind
		if op == shim.Equals {
			left := shim.Unwrap(b.Left)
			if left.Kind == shim.Identifier {
				target, e := c.writableCell(left)
				if e != nil {
					return value{}, e
				}
				v, e := c.expr(b.Right)
				if e != nil {
					return value{}, e
				}
				if e := c.assignCell(x, target, v); e != nil {
					return value{}, e
				}
				return v, nil
			}
			if (left.Kind != shim.Property && left.Kind != shim.Index) || left.QuestionDotToken() != nil {
				break
			}
			o, e := c.expr(left.Expression())
			if e != nil {
				return value{}, e
			}
			key, ok := assignmentKey(left, o.array)
			if ok && o.namespaceCells != nil {
				target := o.namespaceCells[key]
				if target == nil || !target.mutable {
					return value{}, c.fail(c.at(left), "expected mutable namespace field")
				}
				v, e := c.expr(b.Right)
				if e != nil {
					return value{}, e
				}
				c.setCell(x, target, v)
				return v, nil
			}
			if !ok || o.isMap || o.regexp || o.namespace || o.fields == nil || key == "__proto__" {
				break
			}
			v, e := c.expr(b.Right)
			if e != nil {
				return value{}, e
			}
			if o.array && (v.fields != nil || v.nodeHost != noNodeHost) {
				break
			}
			o.fields[key] = v
			c.apply(x, ir.Write, o, c.textValue(left, key), v)
			return v, nil
		}
		a, e := c.expr(b.Left)
		if e != nil {
			return value{}, e
		}
		if op == shim.And || op == shim.Or {
			truth, known := c.valueTruth(a)
			if !known {
				return value{}, c.fail(c.at(x), "unsupported dynamic short-circuit value")
			}
			if truth == (op == shim.Or) {
				return a, nil
			}
			return c.expr(b.Right)
		}
		if op == shim.Nullish {
			if a.null || a.undefined {
				return c.expr(b.Right)
			}
			return a, nil
		}
		z, e := c.expr(b.Right)
		if e != nil {
			return value{}, e
		}
		if op == shim.In && z.array && a.fields == nil && a.nodeHost == noNodeHost {
			return c.apply(x, ir.HasOwn, z, a), nil
		}
		if op == shim.StrictEqual || op == shim.StrictNotEqual {
			// Operands have already been evaluated in order. Fold only
			// known outcomes; other values still use runtime equality.
			left, right := c.valueOp(a), c.valueOp(z)
			if left.Code == ir.Text && right.Code == ir.Text {
				return c.boolean(x, (left.Literal == right.Literal) == (op == shim.StrictEqual)), nil
			}
			// With strict equality, different known runtime tags
			// cannot match. Missing and null are singleton tags.
			leftTag, rightTag := c.strictTag(a), c.strictTag(z)
			if leftTag != "" && rightTag != "" {
				if leftTag != rightTag {
					return c.boolean(x, op == shim.StrictNotEqual), nil
				}
				if leftTag == "undefined" || leftTag == "null" {
					return c.boolean(x, op == shim.StrictEqual), nil
				}
			}
			compare := ir.Equal
			if op == shim.StrictNotEqual {
				compare = ir.NotEqual
			}
			return c.apply(x, compare, a, z), nil
		}
		switch op {
		case shim.LessThan:
			return c.numberRelation(x, ir.NumberLT, a, z)
		case shim.LessThanEqual:
			return c.numberRelation(x, ir.NumberLE, a, z)
		case shim.GreaterThan:
			return c.numberRelation(x, ir.NumberGT, a, z)
		case shim.GreaterThanEqual:
			return c.numberRelation(x, ir.NumberGE, a, z)
		}
		if a.nodeHost != noNodeHost || z.nodeHost != noNodeHost {
			return value{}, c.fail(c.at(x), "unsupported Node perf_hooks coercion")
		}
		if op == shim.Multiply && a.fields == nil && z.fields == nil {
			return c.apply(x, ir.Multiply, a, z), nil
		}
		if op == shim.Plus && a.fields == nil && z.fields == nil {
			out := c.apply(x, ir.Add, a, z)
			// With two proven primitives, a known string operand makes
			// addition string concatenation. Keep that fact for consumers
			// such as conditional results and Error messages.
			leftTag, leftPrimitive := c.primitiveTag(a)
			rightTag, rightPrimitive := c.primitiveTag(z)
			if leftPrimitive && rightPrimitive && (leftTag == "string" || rightTag == "string") {
				return scalarValue(out.id, "string"), nil
			}
			return out, nil
		}
	case shim.Call:
		if !directCall(x) {
			break
		}
		args := x.Arguments()
		callee := shim.Unwrap(x.Expression())
		if c.nodeCJS && shim.Named(stripAssertions(callee), "require") && c.global("require") {
			return c.nodeRequire(x)
		}
		if c.nodeProcessProperty(callee, "nextTick") {
			return c.scheduleNextTick(x)
		}
		if c.stackCaptureMember(callee) {
			return c.captureErrorStack(x)
		}
		if method(x, "console", "log") {
			return c.log(x)
		}
		if callee.Kind == shim.Property && shim.Named(callee.Name(), "then") && callee.QuestionDotToken() == nil {
			return c.schedule(x, callee)
		}
		if callee.Kind == shim.Identifier && !c.global(callee.Text()) || callee.Kind == shim.Arrow || callee.Kind == shim.Call {
			v, e := c.expr(callee)
			if e != nil {
				return value{}, e
			}
			if v.keyAdapter && len(args) == 1 {
				obj, e := c.expr(args[0])
				if e != nil {
					return value{}, e
				}
				if obj.fields == nil || obj.array {
					break
				}
				keys := c.apply(x, ir.Keys, obj)
				return c.apply(x, ir.Join, keys, c.textValue(x, ",")), nil
			}
			if v.fn == nil {
				return value{}, c.fail(c.at(callee), "unsupported non-callable value")
			}
			return c.invoke(x, v.fn)
		}
		if len(args) == 1 && callee.Kind == shim.Property && callee.QuestionDotToken() == nil && (shim.Named(callee.Name(), "push") || shim.Named(callee.Name(), "join") || shim.Named(callee.Name(), "charCodeAt")) {
			o, e := c.expr(callee.Expression())
			if e != nil {
				return value{}, e
			}
			arg, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if o.array && shim.Named(callee.Name(), "join") && arg.isString {
				v := c.apply(x, ir.Join, o, arg)
				v.isString = true
				return v, nil
			}
			if o.array && shim.Named(callee.Name(), "push") && arg.fields == nil && arg.nodeHost == noNodeHost {
				return c.apply(x, ir.Push, o, arg), nil
			}
			if o.isString && shim.Named(callee.Name(), "charCodeAt") && arg.fields == nil && arg.nodeHost == noNodeHost {
				return c.apply(x, ir.CharCode, o, arg), nil
			}
			break
		}
		switch {
		case c.global("Array") && method(x, "Array", "isArray"):
			return c.arrayIsArray(x)
		case len(args) == 1 && c.global("JSON") && method(x, "JSON", "stringify"):
			v, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if c.nodeCJS && containsNodeHost(v) {
				return value{}, c.fail(c.at(x), "unsupported Node perf_hooks serialization")
			}
			return c.apply(x, ir.Stringify, v), nil
		case len(args) == 1 && c.global("Object") && method(x, "Object", "keys"):
			o, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if o.array || (o.fields == nil && !o.nodeHost.perfEntry()) {
				break
			}
			a := c.apply(x, ir.Keys, o)
			a.array = true
			a.fields = map[string]value{}
			return a, nil
		case len(args) == 1 && c.global("structuredClone") && shim.Named(callee, "structuredClone"):
			o, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if o.namespaceCells != nil {
				return value{}, c.fail(c.at(x), "unsupported clone of a namespace")
			}
			if c.nodeCJS && containsNodeHost(o) {
				return value{}, c.fail(c.at(x), "unsupported clone of Node perf_hooks reference")
			}
			cloned := cloneShape(o, map[*int]value{})
			cloned.id = c.apply(x, ir.Clone, o).id
			return cloned, nil
		case len(args) == 2 && c.global("Object") && method(x, "Object", "hasOwn"):
			o, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			k, e := c.expr(args[1])
			if e != nil {
				return value{}, e
			}
			if o.nodeHost.perfEntry() && k.isString ||
				o.fields != nil && k.fields == nil && k.nodeHost == noNodeHost {
				return c.apply(x, ir.HasOwn, o, k), nil
			}
		case len(args) == 1 && c.global("Number") && shim.Named(x.Expression(), "Number"):
			v, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if v.fields == nil && v.nodeHost == noNodeHost {
				return c.apply(x, ir.ToNumber, v), nil
			}
		case len(args) == 1 && c.global("Number") && method(x, "Number", "isNaN"):
			v, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			return c.apply(x, ir.IsNaN, v), nil
		case len(args) == 2 && c.global("Object") && method(x, "Object", "is"):
			a, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			b, e := c.expr(args[1])
			if e != nil {
				return value{}, e
			}
			return c.apply(x, ir.SameValue, a, b), nil
		}
		if callee.Kind == shim.Property && callee.Name().Kind == shim.Identifier {
			return c.methodCall(x, callee)
		}
	}
	return value{}, c.fail(c.at(x), "unsupported expression")
}

func (c *compiler) arrayLiteral(x *shim.Node) (value, error) {
	a := c.apply(x, ir.List)
	a.array = true
	a.fields = map[string]value{}
	for _, item := range x.AsArrayLiteralExpression().Elements.Nodes {
		switch item.Kind {
		case shim.Hole:
			c.apply(item, ir.Hole, a)
		case shim.Spread:
			v, e := c.expr(item.Expression())
			if e != nil {
				return value{}, e
			}
			if !v.isString {
				return value{}, c.fail(c.at(item), "unsupported array spread")
			}
			c.apply(item, ir.SpreadString, a, v)
		default:
			v, e := c.expr(item)
			if e != nil {
				return value{}, e
			}
			if v.fields != nil || v.fn != nil || v.nodeHost != noNodeHost {
				return value{}, c.fail(c.at(item), "unsupported nested array element")
			}
			c.apply(item, ir.Push, a, v)
		}
	}
	return a, nil
}

// Restrict computed writes to literal keys until dynamic shapes are tracked.
func assignmentKey(left *shim.Node, array bool) (string, bool) {
	if left.Kind == shim.Property {
		if array || left.Name().Kind != shim.Identifier {
			return "", false
		}
		return left.Name().Text(), true
	}
	key := shim.Unwrap(left.AsElementAccessExpression().ArgumentExpression)
	if key.Kind != shim.Numeric && key.Kind != shim.String {
		return "", false
	}
	k := key.Text()
	if !array {
		return k, true
	}
	n, e := strconv.ParseUint(k, 10, 32)
	return k, e == nil && n < 1<<32-1 && strconv.FormatUint(n, 10) == k
}

// Clone compile-time shapes separately from the runtime data. Both preserve
// shared children and cycles while isolating later changes to the source.
func cloneShape(src value, seen map[*int]value) value {
	if src.fields == nil {
		return src
	}
	if src.array {
		return value{array: true, fields: map[string]value{}}
	}
	if v, ok := seen[src.identity]; ok {
		return v
	}
	dst := value{identity: new(int), fields: map[string]value{}}
	seen[src.identity] = dst
	for k, child := range src.fields {
		dst.fields[k] = cloneShape(child, seen)
	}
	return dst
}
