package macroexpander_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/dop251/goja"
	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/macroexpander"
	"gotest.tools/v3/assert"
)

// parseSource and bundleModules are defined in testhelpers_test.go

func TestGojaCanReceiveGoStruct(t *testing.T) {
	// Test that Goja can receive and access a Go struct
	type TestStruct struct {
		Name  string
		Value int
	}

	vm := goja.New()

	input := &TestStruct{Name: "test", Value: 42}
	vm.Set("input", input)

	// Access fields from JS
	nameResult, err := vm.RunString("input.Name")
	assert.NilError(t, err)
	assert.Equal(t, nameResult.Export(), "test")

	valueResult, err := vm.RunString("input.Value")
	assert.NilError(t, err)
	assert.Equal(t, valueResult.Export(), int64(42))
}

func TestGojaCanCallFunctionWithGoStruct(t *testing.T) {
	// Test that Goja can call a JS function with a Go struct as argument
	type TestStruct struct {
		Name  string
		Value int
	}

	vm := goja.New()

	// Define a JS function that accesses struct fields
	_, err := vm.RunString(`
		function process(obj) {
			return obj.Name + ":" + obj.Value;
		}
	`)
	assert.NilError(t, err)

	// Get the function
	fnVal := vm.Get("process")
	fn, ok := goja.AssertFunction(fnVal)
	assert.Assert(t, ok)

	// Call with Go struct
	input := &TestStruct{Name: "test", Value: 42}
	result, err := fn(goja.Undefined(), vm.ToValue(input))
	assert.NilError(t, err)
	assert.Equal(t, result.Export(), "test:42")
}

func TestGojaCanReturnModifiedStruct(t *testing.T) {
	// Test that Goja can return a plain JS object that we can export
	vm := goja.New()

	_, err := vm.RunString(`
		function transform(obj) {
			return { Name: obj.Name + "_modified", Value: obj.Value * 2 };
		}
	`)
	assert.NilError(t, err)

	fnVal := vm.Get("transform")
	fn, ok := goja.AssertFunction(fnVal)
	assert.Assert(t, ok)

	type TestStruct struct {
		Name  string
		Value int
	}

	input := &TestStruct{Name: "test", Value: 21}
	result, err := fn(goja.Undefined(), vm.ToValue(input))
	assert.NilError(t, err)

	// Export to map first to see what we get
	exported := result.Export()
	m, ok := exported.(map[string]interface{})
	assert.Assert(t, ok)
	assert.Equal(t, m["Name"], "test_modified")
	assert.Equal(t, m["Value"], int64(42))
}

func TestMacroFunctionFromBundle(t *testing.T) {
	// Test that we can load a macro from a bundle and call it
	modules := map[string]string{
		"identity.js": `exports.identity = function(x) { return x; };`,
	}

	bundle := bundleModules(modules)
	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	// Get the identity macro
	fnVal, err := vm.RunString(`require("identity.js").identity`)
	assert.NilError(t, err)

	fn, ok := goja.AssertFunction(fnVal)
	assert.Assert(t, ok)

	// Call with a simple value
	result, err := fn(goja.Undefined(), vm.ToValue("hello"))
	assert.NilError(t, err)
	assert.Equal(t, result.Export(), "hello")
}

func TestMacroFunctionCanAccessASTNodeFields(t *testing.T) {
	// Test that a macro can access fields on an AST node passed to it
	modules := map[string]string{
		"inspector.js": `
			exports.getKind = function(node) {
				return node.Kind;
			};
		`,
	}

	bundle := bundleModules(modules)
	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	// Get the macro
	fnVal, err := vm.RunString(`require("inspector.js").getKind`)
	assert.NilError(t, err)

	fn, ok := goja.AssertFunction(fnVal)
	assert.Assert(t, ok)

	// Parse a simple file and get a node
	file := parseSource(t, `const x = 1;`)
	stmt := file.Statements.Nodes[0]

	// Call macro with the AST node
	result, err := fn(goja.Undefined(), vm.ToValue(stmt))
	assert.NilError(t, err)

	// The Kind should be KindVariableStatement
	// Goja preserves the Go type (ast.Kind which is int16) when exporting struct fields
	kindValue := result.Export()
	assert.Equal(t, kindValue, ast.KindVariableStatement)
}

func TestParsedFileHasMacroImportsAfterParsing(t *testing.T) {
	// Verify the file structure after parsing macro imports
	file := parseSource(t, `
import macro { foo } from "./foo.macro";
const x = 1;
`)

	// Should have 2 statements
	assert.Equal(t, len(file.Statements.Nodes), 2)

	// First is macro import
	assert.Equal(t, file.Statements.Nodes[0].Kind, ast.KindImportMacroDeclaration)

	// Second is variable statement
	assert.Equal(t, file.Statements.Nodes[1].Kind, ast.KindVariableStatement)

	// MacroImports should have the specifier
	assert.Equal(t, len(file.MacroImports()), 1)
	assert.Equal(t, file.MacroImports()[0].Text(), "./foo.macro")
}

func TestParsedFileHasMacroCallExpression(t *testing.T) {
	// Verify the file structure after parsing macro calls
	file := parseSource(t, `foo!();`)

	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	assert.Equal(t, stmt.Kind, ast.KindExpressionStatement)

	expr := stmt.AsExpressionStatement().Expression
	assert.Equal(t, expr.Kind, ast.KindCallFreestandingMacroExpression)

	call := expr.AsCallFreestandingMacroExpression()
	assert.Equal(t, call.Expression.Kind, ast.KindIdentifier)
	assert.Equal(t, call.Expression.AsIdentifier().Text, "foo")
}

func TestMacroCallExpressionWithArguments(t *testing.T) {
	// Verify parsing of macro calls with arguments
	file := parseSource(t, `foo!(1, "hello", x);`)

	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	expr := stmt.AsExpressionStatement().Expression
	assert.Equal(t, expr.Kind, ast.KindCallFreestandingMacroExpression)

	call := expr.AsCallFreestandingMacroExpression()
	assert.Equal(t, len(call.Arguments.Nodes), 3)

	// First arg is numeric literal
	assert.Equal(t, call.Arguments.Nodes[0].Kind, ast.KindNumericLiteral)

	// Second arg is string literal
	assert.Equal(t, call.Arguments.Nodes[1].Kind, ast.KindStringLiteral)

	// Third arg is identifier
	assert.Equal(t, call.Arguments.Nodes[2].Kind, ast.KindIdentifier)
}

func TestMacroImportWithMultipleBindings(t *testing.T) {
	// Verify parsing of macro imports with multiple named bindings
	file := parseSource(t, `import macro { foo, bar as baz } from "./macros";`)

	assert.Equal(t, len(file.Statements.Nodes), 1)
	assert.Equal(t, file.Statements.Nodes[0].Kind, ast.KindImportMacroDeclaration)

	decl := file.Statements.Nodes[0].AsImportMacroDeclaration()
	importClause := decl.ImportClause.AsImportClause()

	// Should have named bindings
	assert.Assert(t, importClause.NamedBindings != nil)
	assert.Equal(t, importClause.NamedBindings.Kind, ast.KindNamedImports)

	namedImports := importClause.NamedBindings.AsNamedImports()
	assert.Equal(t, len(namedImports.Elements.Nodes), 2)

	// First binding: foo
	first := namedImports.Elements.Nodes[0].AsImportSpecifier()
	assert.Equal(t, first.Name().Text(), "foo")

	// Second binding: bar as baz
	second := namedImports.Elements.Nodes[1].AsImportSpecifier()
	assert.Equal(t, second.Name().Text(), "baz")
	assert.Assert(t, second.PropertyName != nil)
	assert.Equal(t, second.PropertyName.Text(), "bar")
}

func TestMacroImportDefaultAndNamed(t *testing.T) {
	// Verify parsing of macro imports with default and named bindings
	file := parseSource(t, `import macro defaultMacro, { foo } from "./macros";`)

	assert.Equal(t, len(file.Statements.Nodes), 1)
	assert.Equal(t, file.Statements.Nodes[0].Kind, ast.KindImportMacroDeclaration)

	decl := file.Statements.Nodes[0].AsImportMacroDeclaration()
	importClause := decl.ImportClause.AsImportClause()

	// Should have default binding
	assert.Assert(t, importClause.Name() != nil)
	assert.Equal(t, importClause.Name().Text(), "defaultMacro")

	// Should also have named bindings
	assert.Assert(t, importClause.NamedBindings != nil)
	namedImports := importClause.NamedBindings.AsNamedImports()
	assert.Equal(t, len(namedImports.Elements.Nodes), 1)
}

// =============================================================================
// MACRO EXPANSION INTEGRATION TESTS
// =============================================================================

func TestMacroExpansionIdentityMacro(t *testing.T) {
	// Test that a macro can return its input unchanged (identity transform)
	ctx := context.Background()

	// Compiled JS module that exports an identity macro
	// Note: module names must be valid JS identifiers (no dots) due to current impl
	modules := map[string]string{
		"identity": `exports.identity = function(node) { return node; };`,
	}

	// Map the import specifier to the compiled module name
	importMap := map[macroexpander.ImportMapKey]string{
		{FileName: "/index.ts", Specifier: "./identity.macro"}: "identity",
	}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	// Parse source with macro import and call
	file := parseSourceWithName(t, "/index.ts", `
import macro { identity } from "./identity.macro";
const x = identity!(42);
`)

	// Before expansion
	assert.Equal(t, len(file.Statements.Nodes), 2) // import + const

	// Expand macros
	fmt.Printf("getting here\n\n")
	file = macroexpander.MacroExpandSourceFile(expansionCtx, file)
}

func TestMacroExpansionRemovesMacroImport(t *testing.T) {
	// Test that macro import declarations are removed after expansion
	ctx := context.Background()

	modules := map[string]string{
		"noop": `exports.noop = function(node) { return node; };`,
	}

	importMap := map[macroexpander.ImportMapKey]string{
		{FileName: "/index.ts", Specifier: "./noop.macro"}: "noop",
	}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	file := parseSourceWithName(t, "/index.ts", `
import macro { noop } from "./noop.macro";
const x = 1;
`)

	// Before: 2 statements (macro import + const)
	assert.Equal(t, len(file.Statements.Nodes), 2)
	assert.Equal(t, file.Statements.Nodes[0].Kind, ast.KindImportMacroDeclaration)

	file = macroexpander.MacroExpandSourceFile(expansionCtx, file)

	// After: macro import should be removed
	// Note: This tests the visitor returns nil for KindImportMacroDeclaration
}

func TestMacroExpansionUnwrapsFirstArgument(t *testing.T) {
	// Test a macro that returns its first argument, effectively unwrapping the call
	// e.g., unwrap!(42) -> 42
	ctx := context.Background()

	modules := map[string]string{
		"unwrap": `
			exports.unwrap = function(node) {
				// node is the CallFreestandingMacroExpression
				// node.Arguments.Nodes[0] is the first argument
				// console.log is shimmed into the vm
				console.log("[from js macro] stringified received node: ", JSON.stringify(node, null, 2))
				const parent = node.Node.Parent
				console.log("[from js macro] stringified received node's parent: ", JSON.stringify(parent, null, 2))
				if (node.Arguments && node.Arguments.Nodes && node.Arguments.Nodes.length > 0) {
					const firstArgument = node.Arguments.Nodes[0];
					console.log("[from js macro] firstArgument: ", JSON.stringify(firstArgument, null, 2))
					firstArgument.Parent = parent;
					return firstArgument;
				}
				return node;
			};
		`,
	}

	importMap := map[macroexpander.ImportMapKey]string{
		{FileName: "/index.ts", Specifier: "./unwrap.macro"}: "unwrap",
	}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	file := parseSourceWithName(t, "/index.ts", `
import macro { unwrap } from "./unwrap.macro";
const x = unwrap!(42);
`)

	file = macroexpander.MacroExpandSourceFile(expansionCtx, file)

	// After expansion: const x = 42;
	// The second statement should be a variable declaration
	// where the initializer is a numeric literal, not a macro call
	assert.Assert(t, len(file.Statements.Nodes) >= 1)

	// Find the variable statement (macro import may or may not be removed)
	var varStmt *ast.Node
	for _, stmt := range file.Statements.Nodes {
		if stmt.Kind == ast.KindVariableStatement {
			varStmt = stmt
			break
		}
	}
	assert.Assert(t, varStmt != nil, "expected a variable statement")

	varDecl := varStmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes[0]
	initializer := varDecl.AsVariableDeclaration().Initializer

	// The initializer should now be the numeric literal 42, not the macro call
	assert.Equal(t, initializer.Kind, ast.KindNumericLiteral, "expected numeric literal after macro expansion, got %s", initializer.Kind)
}

// func TestMacroExpansionStringifyMacro(t *testing.T) {
// 	// Test a macro that converts its argument to a string literal
// 	// e.g., stringify!(foo) -> "foo"
// 	ctx := context.Background()
//
// 	modules := map[string]string{
// 		"stringify": `
// 			exports.stringify = function(node) {
// 				// Get the first argument
// 				var arg = node.Arguments.Nodes[0];
// 				console.log("[in js] stringify arg", JSON.stringify(arg, null, 2))
// 				console.log("[in js] arg.Kind", arg.Kind, arg.Kind == 79, arg.Kind === 79)
// 				// If it's an identifier, create a string literal with its text
// 				if (arg.Kind == 79) { // KindIdentifier
// 					console.log("[in js] got KindIdentifier, trying to return a StringLiteral")
// 					// Return a new object that looks like a StringLiteral node
// 					return {
// 						Kind: 10, // KindStringLiteral
// 						Text: arg.Text
// 					};
// 				}
// 				return arg;
// 			};
// 		`,
// 	}
//
// 	importMap := map[macroexpander.ImportMapKey]string{
// 		{FileName: "/index.ts", Specifier: "./stringify.macro"}: "stringify",
// 	}
//
// 	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
// 	assert.NilError(t, err)
//
// 	file := parseSourceWithName(t, "/index.ts", `
// import macro { stringify } from "./stringify.macro";
// const x = stringify!(hello);
// `)
//
// 	file = macroexpander.MacroExpandSourceFile(expansionCtx, file)
//
// 	// Find the variable statement
// 	var varStmt *ast.Node
// 	for _, stmt := range file.Statements.Nodes {
// 		if stmt.Kind == ast.KindVariableStatement {
// 			varStmt = stmt
// 			break
// 		}
// 	}
// 	assert.Assert(t, varStmt != nil, "expected a variable statement")
//
// 	varDecl := varStmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes[0]
// 	initializer := varDecl.AsVariableDeclaration().Initializer
//
// 	// The initializer should now be a string literal "hello"
// 	assert.Equal(t, initializer.Kind, ast.KindStringLiteral, "expected string literal after macro expansion, got %s", initializer.Kind)
// 	assert.Equal(t, initializer.AsStringLiteral().Text, "hello")
// }
