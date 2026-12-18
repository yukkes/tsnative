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
	if n.Modifiers() != nil || l.Flags&ast.NodeFlagsBlockScoped != ast.NodeFlagsConst || len(decls) != 1 {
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
	Numeric         = ast.KindNumericLiteral
	Prefix          = ast.KindPrefixUnaryExpression
	Minus           = ast.KindMinusToken
	Plus            = ast.KindPlusToken
	StrictEqual     = ast.KindEqualsEqualsEqualsToken
	FieldAssignment = ast.KindPropertyAssignment
	Equals          = ast.KindEqualsToken
	Null            = ast.KindNullKeyword
	True            = ast.KindTrueKeyword
	False           = ast.KindFalseKeyword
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
