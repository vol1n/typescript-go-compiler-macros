package macroexpander

import (
	"fmt"

	"github.com/dop251/goja"
	"github.com/microsoft/typescript-go/internal/ast"
)

// ============================================
// ENCODING: Go -> JS (for macro input)
// ============================================

// wrapNodeForJS wraps an *ast.Node in a goja Proxy that lazily exposes node properties.
// This allows JS code to access node.Kind, node.Text, node.Arguments, etc. without
// serializing the entire AST tree upfront.
func wrapNodeForJS(vm *goja.Runtime, node *ast.Node) goja.Value {
	if node == nil {
		return goja.Null()
	}

	target := vm.NewObject()

	proxy := vm.NewProxy(target, &goja.ProxyTrapConfig{
		Get: func(t *goja.Object, prop string, receiver goja.Value) goja.Value {
			return getNodeProperty(vm, node, prop)
		},
		Has: func(t *goja.Object, prop string) bool {
			val := getNodeProperty(vm, node, prop)
			return val != nil && !goja.IsUndefined(val)
		},
	})

	return vm.ToValue(proxy)
}

// wrapNodeListForJS wraps an *ast.NodeList for JS access.
// Exposes { Nodes: [...] } structure where each node is wrapped lazily.
func wrapNodeListForJS(vm *goja.Runtime, list *ast.NodeList) goja.Value {
	if list == nil {
		return goja.Null()
	}

	target := vm.NewObject()

	proxy := vm.NewProxy(target, &goja.ProxyTrapConfig{
		Get: func(t *goja.Object, prop string, receiver goja.Value) goja.Value {
			if prop == "Nodes" {
				// Return an array of wrapped nodes
				arr := vm.NewArray()
				for i, n := range list.Nodes {
					arr.Set(fmt.Sprintf("%d", i), wrapNodeForJS(vm, n))
				}
				arr.Set("length", len(list.Nodes))
				return arr
			}
			return goja.Undefined()
		},
		Has: func(t *goja.Object, prop string) bool {
			return prop == "Nodes"
		},
	})

	return vm.ToValue(proxy)
}

// getNodeProperty returns the value of a property on an AST node.
// It handles the mapping from node.Kind to the concrete type and returns
// wrapped child nodes for *ast.Node fields.
func getNodeProperty(vm *goja.Runtime, node *ast.Node, prop string) goja.Value {
	if prop == "Kind" {
		return vm.ToValue(int(node.Kind))
	}

	switch node.Kind {
	// Literals
	case ast.KindIdentifier:
		id := node.AsIdentifier()
		switch prop {
		case "Text":
			return vm.ToValue(id.Text)
		}

	case ast.KindStringLiteral:
		lit := node.AsStringLiteral()
		switch prop {
		case "Text":
			return vm.ToValue(lit.Text)
		}

	case ast.KindNumericLiteral:
		lit := node.AsNumericLiteral()
		switch prop {
		case "Text":
			return vm.ToValue(lit.Text)
		}

	case ast.KindBigIntLiteral:
		lit := node.AsBigIntLiteral()
		switch prop {
		case "Text":
			return vm.ToValue(lit.Text)
		}

	// Expressions
	case ast.KindCallFreestandingMacroExpression:
		call := node.AsCallFreestandingMacroExpression()
		switch prop {
		case "Expression":
			return wrapNodeForJS(vm, call.Expression)
		case "Arguments":
			return wrapNodeListForJS(vm, call.Arguments)
		case "ExclamationMarkToken":
			return wrapNodeForJS(vm, call.ExclamationMarkToken)
		}

	case ast.KindCallExpression:
		call := node.AsCallExpression()
		switch prop {
		case "Expression":
			return wrapNodeForJS(vm, call.Expression)
		case "Arguments":
			return wrapNodeListForJS(vm, call.Arguments)
		case "TypeArguments":
			return wrapNodeListForJS(vm, call.TypeArguments)
		}

	case ast.KindPropertyAccessExpression:
		pae := node.AsPropertyAccessExpression()
		switch prop {
		case "Expression":
			return wrapNodeForJS(vm, pae.Expression)
		case "Name":
			return wrapNodeForJS(vm, pae.Name())
		}

	case ast.KindBinaryExpression:
		bin := node.AsBinaryExpression()
		switch prop {
		case "Left":
			return wrapNodeForJS(vm, bin.Left)
		case "Right":
			return wrapNodeForJS(vm, bin.Right)
		case "OperatorToken":
			return wrapNodeForJS(vm, bin.OperatorToken)
		}

	case ast.KindPrefixUnaryExpression:
		pre := node.AsPrefixUnaryExpression()
		switch prop {
		case "Operator":
			return vm.ToValue(int(pre.Operator))
		case "Operand":
			return wrapNodeForJS(vm, pre.Operand)
		}

	case ast.KindParenthesizedExpression:
		paren := node.AsParenthesizedExpression()
		switch prop {
		case "Expression":
			return wrapNodeForJS(vm, paren.Expression)
		}

	case ast.KindArrayLiteralExpression:
		arr := node.AsArrayLiteralExpression()
		switch prop {
		case "Elements":
			return wrapNodeListForJS(vm, arr.Elements)
		case "MultiLine":
			return vm.ToValue(arr.MultiLine)
		}

	case ast.KindObjectLiteralExpression:
		obj := node.AsObjectLiteralExpression()
		switch prop {
		case "Properties":
			return wrapNodeListForJS(vm, obj.Properties)
		case "MultiLine":
			return vm.ToValue(obj.MultiLine)
		}

	case ast.KindPropertyAssignment:
		pa := node.AsPropertyAssignment()
		switch prop {
		case "Name":
			return wrapNodeForJS(vm, pa.Name())
		case "Initializer":
			return wrapNodeForJS(vm, pa.Initializer)
		}

	case ast.KindExpressionStatement:
		es := node.AsExpressionStatement()
		switch prop {
		case "Expression":
			return wrapNodeForJS(vm, es.Expression)
		}

	// Tokens - return Kind for these
	case ast.KindPlusToken,
		ast.KindMinusToken,
		ast.KindAsteriskToken,
		ast.KindSlashToken,
		ast.KindPercentToken,
		ast.KindAsteriskAsteriskToken,
		ast.KindLessThanToken,
		ast.KindLessThanEqualsToken,
		ast.KindGreaterThanToken,
		ast.KindGreaterThanEqualsToken,
		ast.KindEqualsEqualsToken,
		ast.KindEqualsEqualsEqualsToken,
		ast.KindExclamationEqualsToken,
		ast.KindExclamationEqualsEqualsToken,
		ast.KindAmpersandAmpersandToken,
		ast.KindBarBarToken,
		ast.KindAmpersandToken,
		ast.KindBarToken,
		ast.KindCaretToken,
		ast.KindEqualsToken,
		ast.KindPlusEqualsToken,
		ast.KindMinusEqualsToken,
		ast.KindAsteriskEqualsToken,
		ast.KindSlashEqualsToken,
		ast.KindTrueKeyword,
		ast.KindFalseKeyword,
		ast.KindNullKeyword:
		// Tokens only have Kind, no other meaningful properties
		return goja.Undefined()
	}

	return goja.Undefined()
}

// ============================================
// DECODING: JS -> Go (for macro output)
// ============================================

// reconstructNode takes a goja Value representing a JS object with AST node structure
// and reconstructs it as a proper Go AST node using the NodeFactory.
// This is used to convert macro return values back into valid AST nodes.
//
// If the value is already a Go *ast.Node (e.g., passed through unchanged from macro input),
// it is returned directly without reconstruction.
func reconstructNode(factory *ast.NodeFactory, vm *goja.Runtime, val goja.Value) *ast.Node {
	if val == nil || goja.IsUndefined(val) || goja.IsNull(val) {
		return nil
	}

	obj := val.ToObject(vm)
	if obj == nil {
		return nil
	}

	kindVal := obj.Get("Kind")
	if kindVal == nil || goja.IsUndefined(kindVal) {
		panic("reconstructNode: missing Kind field")
	}
	kind := ast.Kind(kindVal.ToInteger())

	switch kind {
	// Literals
	case ast.KindIdentifier:
		text := obj.Get("Text").String()
		if factory == nil {
			panic("factory is nil!")
		}
		result := factory.NewIdentifier(text)
		return result

	case ast.KindStringLiteral:
		text := obj.Get("Text").String()
		return factory.NewStringLiteral(text, 0)

	case ast.KindNumericLiteral:
		text := obj.Get("Text").String()
		return factory.NewNumericLiteral(text, 0)

	case ast.KindBigIntLiteral:
		text := obj.Get("Text").String()
		return factory.NewBigIntLiteral(text, 0)

	case ast.KindTrueKeyword:
		return factory.NewToken(ast.KindTrueKeyword)

	case ast.KindFalseKeyword:
		return factory.NewToken(ast.KindFalseKeyword)

	case ast.KindNullKeyword:
		return factory.NewToken(ast.KindNullKeyword)

	// Expressions
	case ast.KindCallFreestandingMacroExpression:
		expr := reconstructNode(factory, vm, obj.Get("Expression"))
		args := reconstructNodeList(factory, vm, obj.Get("Arguments"))
		result := factory.NewCallFreestandingMacroExpression(expr, nil, args, 0)
		return result

	case ast.KindCallExpression:
		expr := reconstructNode(factory, vm, obj.Get("Expression"))
		args := reconstructNodeList(factory, vm, obj.Get("Arguments"))
		typeArgs := reconstructNodeList(factory, vm, obj.Get("TypeArguments"))
		return factory.NewCallExpression(expr, nil, typeArgs, args, 0)

	case ast.KindPropertyAccessExpression:
		expr := reconstructNode(factory, vm, obj.Get("Expression"))
		name := reconstructNode(factory, vm, obj.Get("Name"))
		return factory.NewPropertyAccessExpression(expr, nil, name, 0)

	case ast.KindBinaryExpression:
		left := reconstructNode(factory, vm, obj.Get("Left"))
		right := reconstructNode(factory, vm, obj.Get("Right"))
		operatorToken := reconstructToken(factory, vm, obj.Get("OperatorToken"))
		return factory.NewBinaryExpression(nil, left, nil, operatorToken, right)

	case ast.KindPrefixUnaryExpression:
		operatorKind := ast.Kind(obj.Get("Operator").ToInteger())
		operand := reconstructNode(factory, vm, obj.Get("Operand"))
		return factory.NewPrefixUnaryExpression(operatorKind, operand)

	case ast.KindParenthesizedExpression:
		expr := reconstructNode(factory, vm, obj.Get("Expression"))
		return factory.NewParenthesizedExpression(expr)

	case ast.KindArrayLiteralExpression:
		elements := reconstructNodeList(factory, vm, obj.Get("Elements"))
		multiLine := obj.Get("MultiLine").ToBoolean()
		return factory.NewArrayLiteralExpression(elements, multiLine)

	case ast.KindObjectLiteralExpression:
		properties := reconstructNodeList(factory, vm, obj.Get("Properties"))
		multiLine := obj.Get("MultiLine").ToBoolean()
		return factory.NewObjectLiteralExpression(properties, multiLine)

	case ast.KindPropertyAssignment:
		name := reconstructNode(factory, vm, obj.Get("Name"))
		initializer := reconstructNode(factory, vm, obj.Get("Initializer"))
		return factory.NewPropertyAssignment(nil, name, nil, nil, initializer)

	case ast.KindExpressionStatement:
		expr := reconstructNode(factory, vm, obj.Get("Expression"))
		return factory.NewExpressionStatement(expr)

	// Tokens - for operators etc.
	case ast.KindPlusToken,
		ast.KindMinusToken,
		ast.KindAsteriskToken,
		ast.KindSlashToken,
		ast.KindPercentToken,
		ast.KindAsteriskAsteriskToken,
		ast.KindLessThanToken,
		ast.KindLessThanEqualsToken,
		ast.KindGreaterThanToken,
		ast.KindGreaterThanEqualsToken,
		ast.KindEqualsEqualsToken,
		ast.KindEqualsEqualsEqualsToken,
		ast.KindExclamationEqualsToken,
		ast.KindExclamationEqualsEqualsToken,
		ast.KindAmpersandAmpersandToken,
		ast.KindBarBarToken,
		ast.KindAmpersandToken,
		ast.KindBarToken,
		ast.KindCaretToken,
		ast.KindEqualsToken,
		ast.KindPlusEqualsToken,
		ast.KindMinusEqualsToken,
		ast.KindAsteriskEqualsToken,
		ast.KindSlashEqualsToken:
		return factory.NewToken(kind)

	default:
		panic(fmt.Sprintf("reconstructNode: unsupported node kind %s (%d)", kind.String(), kind))
	}
}

// reconstructToken reconstructs a token node from a goja Value.
// TokenNode is an alias for Node, so we return *ast.Node.
func reconstructToken(factory *ast.NodeFactory, vm *goja.Runtime, val goja.Value) *ast.Node {
	if val == nil || goja.IsUndefined(val) || goja.IsNull(val) {
		return nil
	}

	obj := val.ToObject(vm)
	if obj == nil {
		return nil
	}

	kindVal := obj.Get("Kind")
	if kindVal == nil || goja.IsUndefined(kindVal) {
		panic("reconstructToken: missing Kind field")
	}
	kind := ast.Kind(kindVal.ToInteger())

	return factory.NewToken(kind)
}

// reconstructNodeList reconstructs a NodeList from a goja Value.
// It handles both { Nodes: [...] } structure (Go style) and plain arrays.
func reconstructNodeList(factory *ast.NodeFactory, vm *goja.Runtime, val goja.Value) *ast.NodeList {
	if val == nil || goja.IsUndefined(val) || goja.IsNull(val) {
		return nil
	}

	obj := val.ToObject(vm)
	if obj == nil {
		return nil
	}

	// Check for { Nodes: [...] } structure
	nodesVal := obj.Get("Nodes")
	if nodesVal != nil && !goja.IsUndefined(nodesVal) && !goja.IsNull(nodesVal) {
		return reconstructNodeListFromArray(factory, vm, nodesVal)
	}

	// Check if it's a plain array
	if isArray(vm, obj) {
		return reconstructNodeListFromArray(factory, vm, val)
	}

	return nil
}

// reconstructNodeListFromArray reconstructs a NodeList from a JS array.
func reconstructNodeListFromArray(factory *ast.NodeFactory, vm *goja.Runtime, val goja.Value) *ast.NodeList {
	if val == nil || goja.IsUndefined(val) || goja.IsNull(val) {
		return nil
	}

	obj := val.ToObject(vm)
	if obj == nil {
		return nil
	}

	length := int(obj.Get("length").ToInteger())
	if length == 0 {
		return factory.NewNodeList(nil)
	}

	nodes := make([]*ast.Node, length)
	for i := 0; i < length; i++ {
		elem := obj.Get(fmt.Sprintf("%d", i))
		nodes[i] = reconstructNode(factory, vm, elem)
	}

	return factory.NewNodeList(nodes)
}

// isArray checks if a goja Object is a JavaScript array.
func isArray(vm *goja.Runtime, obj *goja.Object) bool {
	arrayClass, _ := vm.RunString("Array")
	isArrayFunc, _ := vm.RunString("Array.isArray")
	if isArrayFunc == nil {
		return false
	}
	callable, ok := goja.AssertFunction(isArrayFunc)
	if !ok {
		return false
	}
	result, err := callable(arrayClass, obj)
	if err != nil {
		return false
	}
	return result.ToBoolean()
}
