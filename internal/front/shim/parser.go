// Package shim confines the upstream internal imports to a compatible module.
package shim

import (
	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/core"
	"github.com/microsoft/typescript-go/internal/parser"
	"github.com/microsoft/typescript-go/internal/scanner"
)

type Node = ast.Node

func Parse(src string) ([]*Node, int, string) {
	f := parser.ParseSourceFile(ast.SourceFileParseOptions{FileName: "/input.ts", Path: "/input.ts"}, src, core.ScriptKindTS)
	if ds := f.Diagnostics(); len(ds) > 0 {
		d := ds[0]
		for _, other := range ds[1:] {
			if other.Pos() < d.Pos() {
				d = other
			}
		}
		return nil, d.Pos(), d.String()
	}
	return f.Statements.Nodes, 0, ""
}
func Start(src string, n *Node) int { return scanner.SkipTrivia(src, n.Pos()) }
func Unwrap(n *Node) *Node {
	for n.Kind == ast.KindParenthesizedExpression {
		n = n.Expression()
	}
	return n
}
func Named(n *Node, name string) bool { return n.Kind == ast.KindIdentifier && n.Text() == name }
func Shadows(n *Node, name string) bool {
	switch n.Kind {
	case ast.KindVariableStatement:
		for _, d := range n.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
			if Named(d.Name(), name) {
				return true
			}
		}
	case ast.KindFunctionDeclaration, ast.KindClassDeclaration:
		return n.Name() != nil && Named(n.Name(), name)
	}
	return false
}

const (
	Debugger  = ast.KindDebuggerStatement
	Statement = ast.KindExpressionStatement
	Call      = ast.KindCallExpression
	Property  = ast.KindPropertyAccessExpression
	String    = ast.KindStringLiteral
)
const (
	Variable   = ast.KindVariableStatement
	Identifier = ast.KindIdentifier
	Object     = ast.KindObjectLiteralExpression
	Assignment = ast.KindBinaryExpression
)

func Const(n *Node) (name, init *Node) {
	l := n.AsVariableStatement().DeclarationList
	decls := l.AsVariableDeclarationList().Declarations.Nodes
	if (n.Modifiers() != nil && !Exported(n)) || l.Flags&ast.NodeFlagsBlockScoped != ast.NodeFlagsConst || len(decls) != 1 {
		return nil, nil
	}
	d := decls[0].AsVariableDeclaration()
	if d.Name().Kind != Identifier || d.Initializer == nil || d.ExclamationToken != nil {
		return nil, nil
	}
	return d.Name(), Unwrap(d.Initializer)
}
func Field(n *Node) (key, value *Node) {
	props := n.AsObjectLiteralExpression().Properties.Nodes
	if len(props) != 1 || props[0].Kind != ast.KindPropertyAssignment {
		return nil, nil
	}
	p := props[0].AsPropertyAssignment()
	if p.Name().Kind != Identifier || p.Name().Text() == "__proto__" || p.Initializer == nil {
		return nil, nil
	}
	return p.Name(), Unwrap(p.Initializer)
}
func Assign(n *Node) (left, right *Node) {
	b := n.AsBinaryExpression()
	if b.OperatorToken.Kind != ast.KindEqualsToken {
		return nil, nil
	}
	return Unwrap(b.Left), Unwrap(b.Right)
}

const TaggedTemplate = ast.KindTaggedTemplateExpression

// RawTemplate returns the literal token, including delimiters. The parser's
// cooked text would lose the distinction between a backslash and an escape.
func RawTemplate(n *Node) *Node {
	tag := n.AsTaggedTemplateExpression()
	prop := Unwrap(tag.Tag)
	if tag.QuestionDotToken != nil || tag.TypeArguments != nil || prop.Kind != Property ||
		prop.QuestionDotToken() != nil || !Named(Unwrap(prop.Expression()), "String") ||
		!Named(prop.Name(), "raw") || tag.Template.Kind != ast.KindNoSubstitutionTemplateLiteral {
		return nil
	}
	return tag.Template
}

const (
	Numeric          = ast.KindNumericLiteral
	Regexp           = ast.KindRegularExpressionLiteral
	Conditional      = ast.KindConditionalExpression
	If               = ast.KindIfStatement
	Bang             = ast.KindExclamationToken
	Prefix           = ast.KindPrefixUnaryExpression
	Minus            = ast.KindMinusToken
	Plus             = ast.KindPlusToken
	StrictEqual      = ast.KindEqualsEqualsEqualsToken
	LessThan         = ast.KindLessThanToken
	LessThanEqual    = ast.KindLessThanEqualsToken
	GreaterThan      = ast.KindGreaterThanToken
	GreaterThanEqual = ast.KindGreaterThanEqualsToken
	FieldAssignment  = ast.KindPropertyAssignment
	Equals           = ast.KindEqualsToken
	Null             = ast.KindNullKeyword
	True             = ast.KindTrueKeyword
	False            = ast.KindFalseKeyword
)
const (
	Interface = ast.KindInterfaceDeclaration
	Delete    = ast.KindDeleteExpression
	Array     = ast.KindArrayLiteralExpression
	Hole      = ast.KindOmittedExpression
	Spread    = ast.KindSpreadElement
	Index     = ast.KindElementAccessExpression
	In        = ast.KindInKeyword
)
const (
	Assertion        = ast.KindAsExpression
	SpreadAssignment = ast.KindSpreadAssignment
	StrictNotEqual   = ast.KindExclamationEqualsEqualsToken
)

const (
	Function  = ast.KindFunctionDeclaration
	Arrow     = ast.KindArrowFunction
	Return    = ast.KindReturnStatement
	Block     = ast.KindBlock
	Increment = ast.KindPlusPlusToken
	Nullish   = ast.KindQuestionQuestionToken
	TypeOf    = ast.KindTypeOfExpression
	TypeAlias = ast.KindTypeAliasDeclaration
	Shorthand = ast.KindShorthandPropertyAssignment
)

// ModuleLet identifies the confined runtime export: one lexical let,
// no initializer, with an optional type annotation. Scope admission
// belongs to the frontend, not this parser helper.
func ModuleLet(n *Node) *Node {
	if n.Kind != Variable || !Exported(n) {
		return nil
	}
	l := n.AsVariableStatement().DeclarationList
	decls := l.AsVariableDeclarationList().Declarations.Nodes
	if l.Flags&ast.NodeFlagsBlockScoped != ast.NodeFlagsLet || len(decls) != 1 {
		return nil
	}
	d := decls[0].AsVariableDeclaration()
	if d.Name().Kind == Identifier && d.Initializer == nil {
		return d.Name()
	}
	return nil
}

func Local(n *Node, namespace bool) (name, init *Node, mutable bool) {
	l := n.AsVariableStatement().DeclarationList
	if l.Flags&ast.NodeFlagsBlockScoped == ast.NodeFlagsLet && (n.Modifiers() == nil || namespace && Exported(n)) && len(l.AsVariableDeclarationList().Declarations.Nodes) == 1 {
		d := l.AsVariableDeclarationList().Declarations.Nodes[0].AsVariableDeclaration()
		if d.Name().Kind == Identifier {
			if d.Initializer == nil {
				return d.Name(), nil, true
			}
			return d.Name(), Unwrap(d.Initializer), true
		}
	}
	name, init = Const(n)
	return name, init, false
}

const Import = ast.KindImportDeclaration

func Exported(n *Node) bool {
	mods := n.ModifierNodes()
	if n.Kind == Enum && len(mods) == 2 && mods[0].Kind == ast.KindExportKeyword && mods[1].Kind == ast.KindConstKeyword {
		return true
	}
	return len(mods) == 1 && mods[0].Kind == ast.KindExportKeyword
}

type ImportName struct {
	Remote, Local string
	Namespace     bool
}

func Imports(n *Node) (string, []ImportName, bool) {
	d := n.AsImportDeclaration()
	if d.ModuleSpecifier.Kind != String || d.Attributes != nil {
		return "", nil, false
	}
	path := d.ModuleSpecifier.Text()
	if d.ImportClause == nil {
		return path, nil, true
	}
	clause := d.ImportClause.AsImportClause()
	if clause.PhaseModifier == ast.KindTypeKeyword {
		return "", nil, true
	}
	if clause.Name() == nil && clause.NamedBindings != nil && clause.NamedBindings.Kind == ast.KindNamespaceImport && clause.PhaseModifier == ast.KindUnknown {
		return path, []ImportName{{Namespace: true, Local: clause.NamedBindings.Name().Text()}}, true
	}
	if clause.Name() != nil || clause.NamedBindings == nil || clause.NamedBindings.Kind != ast.KindNamedImports || clause.PhaseModifier != ast.KindUnknown {
		return "", nil, false
	}
	var names []ImportName
	for _, v := range clause.NamedBindings.AsNamedImports().Elements.Nodes {
		item := v.AsImportSpecifier()
		if item.IsTypeOnly {
			continue
		}
		local := item.Name().Text()
		remote := local
		if item.PropertyName != nil {
			remote = item.PropertyName.Text()
		}
		names = append(names, ImportName{Remote: remote, Local: local})
	}
	return path, names, true
}

const (
	Method   = ast.KindMethodDeclaration
	Getter   = ast.KindGetAccessor
	This     = ast.KindThisKeyword
	Super    = ast.KindSuperKeyword
	Class    = ast.KindClassDeclaration
	New      = ast.KindNewExpression
	And      = ast.KindAmpersandAmpersandToken
	Or       = ast.KindBarBarToken
	Try      = ast.KindTryStatement
	ForOf    = ast.KindForOfStatement
	For      = ast.KindForStatement
	Yield    = ast.KindYieldExpression
	Break    = ast.KindBreakStatement
	Throw    = ast.KindThrowStatement
	Continue = ast.KindContinueStatement
)

func BaseClass(n *Node) (*Node, bool) {
	t := n.AsClassDeclaration()
	if t.HeritageClauses == nil {
		return nil, true
	}
	if len(t.HeritageClauses.Nodes) != 1 {
		return nil, false
	}
	h := t.HeritageClauses.Nodes[0].AsHeritageClause()
	if h.Token != ast.KindExtendsKeyword || len(h.Types.Nodes) != 1 {
		return nil, false
	}
	base := h.Types.Nodes[0].Expression()
	return base, base.Kind == Identifier
}
func LoopBinding(n *Node) *Node {
	loop := n.AsForInOrOfStatement()
	if loop.AwaitModifier != nil || loop.Initializer.Kind != ast.KindVariableDeclarationList || loop.Initializer.Flags&ast.NodeFlagsConst == 0 {
		return nil
	}
	decls := loop.Initializer.AsVariableDeclarationList().Declarations.Nodes
	if len(decls) != 1 || decls[0].Name().Kind != Identifier {
		return nil
	}
	return decls[0].Name()
}

const Export = ast.KindExportDeclaration

type ExportList struct {
	Path           string
	Names          []ImportName
	Star, TypeOnly bool
}

func Exports(n *Node) (ExportList, bool) {
	d := n.AsExportDeclaration()
	var list ExportList
	if d.IsTypeOnly {
		list.TypeOnly = true
		return list, true
	}
	if d.Attributes != nil {
		return list, false
	}
	if d.ModuleSpecifier != nil {
		if d.ModuleSpecifier.Kind != String {
			return list, false
		}
		list.Path = d.ModuleSpecifier.Text()
	}
	if d.ExportClause == nil {
		list.Star = true
		return list, list.Path != ""
	}
	if d.ExportClause.Kind != ast.KindNamedExports {
		return list, false
	}
	for _, spec := range d.ExportClause.AsNamedExports().Elements.Nodes {
		item := spec.AsExportSpecifier()
		if item.IsTypeOnly {
			continue
		}
		local := item.Name().Text()
		remote := local
		if item.PropertyName != nil {
			remote = item.PropertyName.Text()
		}
		list.Names = append(list.Names, ImportName{Local: local, Remote: remote})
	}
	return list, true
}

const (
	ClassField    = ast.KindPropertyDeclaration
	Postfix       = ast.KindPostfixUnaryExpression
	Multiply      = ast.KindAsteriskToken
	Template      = ast.KindTemplateExpression
	PlainTemplate = ast.KindNoSubstitutionTemplateLiteral
)

func Ambient(n *Node) bool {
	switch n.Kind {
	case Function, Variable, Class, Enum, Namespace:
		if n.Kind == Function && n.Body() == nil {
			return true
		}
		return n.ModifierFlags()&ast.ModifierFlagsAmbient != 0
	}
	return false
}

const Enum = ast.KindEnumDeclaration

// ParameterBindings returns a plain parameter or its shorthand object fields.
func ParameterBindings(param *Node) ([]*Node, bool) {
	name := param.Name()
	if name.Kind == ast.KindIdentifier {
		return []*Node{param}, true
	}
	if param.AsParameterDeclaration().DotDotDotToken != nil {
		return nil, false
	}
	return shorthandObjectBindings(name)
}

// ConstObjectBindings recognises a single unexported const with an
// initializer and plain object shorthand entries.
func ConstObjectBindings(n *Node) (elements []*Node, init *Node, ok bool) {
	if n.Kind != Variable || n.Modifiers() != nil {
		return nil, nil, false
	}
	list := n.AsVariableStatement().DeclarationList
	decls := list.AsVariableDeclarationList().Declarations.Nodes
	if list.Flags&ast.NodeFlagsBlockScoped != ast.NodeFlagsConst || len(decls) != 1 {
		return nil, nil, false
	}
	decl := decls[0].AsVariableDeclaration()
	if decl.Initializer == nil || decl.ExclamationToken != nil {
		return nil, nil, false
	}
	elements, ok = shorthandObjectBindings(decl.Name())
	if !ok || len(elements) == 0 {
		return nil, nil, false
	}
	return elements, Unwrap(decl.Initializer), true
}

func shorthandObjectBindings(name *Node) ([]*Node, bool) {
	if name.Kind != ast.KindObjectBindingPattern {
		return nil, false
	}
	elems := name.AsBindingPattern().Elements.Nodes
	for _, el := range elems {
		b := el.AsBindingElement()
		if b.DotDotDotToken != nil || b.PropertyName != nil || b.Initializer != nil || el.Name().Kind != ast.KindIdentifier {
			return nil, false
		}
	}
	return elems, true
}

const Namespace = ast.KindModuleDeclaration

func NamespaceBlock(n *Node) (name *Node, statements []*Node) {
	d := n.AsModuleDeclaration()
	if d.Keyword != ast.KindNamespaceKeyword || d.Name().Kind != Identifier ||
		d.Body == nil || d.Body.Kind != ast.KindModuleBlock ||
		(n.Modifiers() != nil && !Exported(n)) {
		return nil, nil
	}
	return d.Name(), d.Body.AsModuleBlock().Statements.Nodes
}

func ConstEnum(n *Node) bool {
	return n.Kind == Enum && n.ModifierFlags()&ast.ModifierFlagsConst != 0
}

// Declare fields are type-only and must not add an own property.
func DeclaredField(n *Node) bool {
	return n.Kind == ClassField && n.Name().Kind == Identifier &&
		n.ModifierFlags()&ast.ModifierFlagsAmbient != 0 &&
		n.AsPropertyDeclaration().Initializer == nil
}

const Constructor = ast.KindConstructor

// ClassFieldModifiers accepts runtime static and type-only modifiers
// readonly/private. An ECMAScript #private identifier is not an ordinary
// field and is rejected separately; this does not implement type checking.
func ClassFieldModifiers(n *Node) (static, ok bool) {
	for _, modifier := range n.ModifierNodes() {
		switch modifier.Kind {
		case ast.KindStaticKeyword:
			static = true
		case ast.KindReadonlyKeyword, ast.KindPrivateKeyword:
		default:
			return false, false
		}
	}
	return static, true
}

// StaticMethod accepts a synchronous identifier method with only the static modifier.
func StaticMethod(n *Node) bool {
	if n.Kind != Method {
		return false
	}
	mods := n.ModifierNodes()
	return len(mods) == 1 && mods[0].Kind == ast.KindStaticKeyword
}

// ForCounter exposes a single let counter and the loop's three executable regions.
func ForCounter(n *Node) (name, initial, condition, post, body *Node) {
	f := n.AsForStatement()
	if f.Initializer == nil || f.Initializer.Kind != ast.KindVariableDeclarationList ||
		f.Initializer.Flags&ast.NodeFlagsBlockScoped != ast.NodeFlagsLet {
		return
	}
	ds := f.Initializer.AsVariableDeclarationList().Declarations.Nodes
	if len(ds) != 1 || ds[0].Name().Kind != Identifier || ds[0].Initializer() == nil {
		return
	}
	return ds[0].Name(), ds[0].Initializer(), f.Condition, f.Incrementor, f.Statement
}

// ArrowStackName recognises explicit lexical inference and genuinely unnamed
// callback/IIFE arrows. Other binding patterns remain unknown.
func ArrowStackName(arrow *Node) (string, bool) {
	if arrow.Kind != ast.KindArrowFunction {
		return "", false
	}
	n := arrow
	for parent := n.Parent; parent != nil; parent = n.Parent {
		switch parent.Kind {
		case ast.KindParenthesizedExpression, ast.KindAsExpression:
			n = parent
			continue
		case ast.KindVariableDeclaration:
			d := parent.AsVariableDeclaration()
			if d.Initializer == n && d.Name() != nil && d.Name().Kind == Identifier {
				return d.Name().Text(), true
			}
		case ast.KindCallExpression:
			call := parent.AsCallExpression()
			if call.Expression == n {
				return "", true
			}
			if call.Arguments != nil {
				for _, arg := range call.Arguments.Nodes {
					if arg == n {
						return "", true
					}
				}
			}
		}
		break
	}
	return "", false
}
