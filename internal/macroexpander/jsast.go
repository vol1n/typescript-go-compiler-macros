package macroexpander

import (
	"github.com/microsoft/typescript-go/internal/ast"
)

type ApiAstNode struct {
	kind     string
	children func() []*ApiAstNode
}

func serializeAstNode(node *ast.Node) *ApiAstNode {

	panic("todo")
}

func deserializeAstNode(node *ApiAstNode) *ast.Node {

	panic("todo")
}
