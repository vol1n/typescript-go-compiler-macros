package parser_test

import (
	"testing"

	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/core"
	"github.com/microsoft/typescript-go/internal/parser"
	"github.com/microsoft/typescript-go/internal/tspath"
	"gotest.tools/v3/assert"
)

func parseTestSource(tb testing.TB, sourceText string) *ast.SourceFile {
	tb.Helper()
	fileName := "/index.ts"
	opts := ast.SourceFileParseOptions{
		FileName:         fileName,
		Path:             tspath.Path(fileName),
		JSDocParsingMode: ast.JSDocParsingModeParseForTypeErrors,
	}
	return parser.ParseSourceFile(opts, sourceText, core.GetScriptKindFromFileName(fileName))
}

// --- import macro tests ---

func TestParseImportMacroDeclaration(t *testing.T) {
	file := parseTestSource(t, `import macro { foo } from "./foo.macro";`)

	assert.Equal(t, len(file.Statements.Nodes), 1)
	stmt := file.Statements.Nodes[0]
	assert.Equal(t, stmt.Kind, ast.KindImportMacroDeclaration)

	decl := stmt.AsImportMacroDeclaration()
	assert.Assert(t, decl.ModuleSpecifier != nil)
	assert.Equal(t, decl.ModuleSpecifier.Text(), "./foo.macro")

	assert.Equal(t, len(file.Imports()), 0)
	assert.Equal(t, len(file.MacroImports()), 1)
	assert.Equal(t, file.MacroImports()[0].Text(), "./foo.macro")
}

func TestParseImportMacroDefaultBinding(t *testing.T) {
	file := parseTestSource(t, `import macro Foo from "./foo.macro";`)

	assert.Equal(t, len(file.Statements.Nodes), 1)
	stmt := file.Statements.Nodes[0]
	assert.Equal(t, stmt.Kind, ast.KindImportMacroDeclaration)

	decl := stmt.AsImportMacroDeclaration()
	assert.Assert(t, decl.ImportClause != nil)

	clause := decl.ImportClause.AsImportClause()
	assert.Assert(t, clause.Name() != nil)
	assert.Equal(t, clause.Name().Text(), "Foo")
}

func TestParseImportMacroMixedBindings(t *testing.T) {
	file := parseTestSource(t, `import macro Foo, { bar, baz as qux } from "./foo.macro";`)

	assert.Equal(t, len(file.Statements.Nodes), 1)
	stmt := file.Statements.Nodes[0]
	assert.Equal(t, stmt.Kind, ast.KindImportMacroDeclaration)

	decl := stmt.AsImportMacroDeclaration()
	clause := decl.ImportClause.AsImportClause()

	// Default binding
	assert.Assert(t, clause.Name() != nil)
	assert.Equal(t, clause.Name().Text(), "Foo")

	// Named bindings
	assert.Assert(t, clause.NamedBindings != nil)
	assert.Equal(t, clause.NamedBindings.Kind, ast.KindNamedImports)

	namedImports := clause.NamedBindings.AsNamedImports()
	assert.Equal(t, len(namedImports.Elements.Nodes), 2)

	// First specifier: bar
	spec0 := namedImports.Elements.Nodes[0].AsImportSpecifier()
	assert.Equal(t, spec0.Name().Text(), "bar")

	// Second specifier: baz as qux
	spec1 := namedImports.Elements.Nodes[1].AsImportSpecifier()
	assert.Equal(t, spec1.Name().Text(), "qux")
	assert.Assert(t, spec1.PropertyName != nil)
	assert.Equal(t, spec1.PropertyName.Text(), "baz")
}

// --- freestanding macro call tests ---

func TestParseFreestandingMacroCall(t *testing.T) {
	file := parseTestSource(t, `foo!();`)
	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	assert.Equal(t, stmt.Kind, ast.KindExpressionStatement)

	exprStmt := stmt.AsExpressionStatement()
	assert.Assert(t, exprStmt.Expression != nil)
	t.Logf("[test] expression kind: %v", exprStmt.Expression.Kind)
	assert.Equal(t, exprStmt.Expression.Kind, ast.KindCallFreestandingMacroExpression)

	call := exprStmt.Expression.AsCallFreestandingMacroExpression()
	assert.Assert(t, call.Expression != nil)
	assert.Equal(t, call.Expression.Kind, ast.KindIdentifier)
	assert.Assert(t, call.ExclamationMarkToken != nil)
	assert.Assert(t, call.Arguments != nil)
	assert.Equal(t, len(call.Arguments.Nodes), 0)
}

func TestParseFreestandingMacroCallWithArgs(t *testing.T) {
	file := parseTestSource(t, `foo!(a, b, "c");`)
	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	exprStmt := stmt.AsExpressionStatement()
	assert.Equal(t, exprStmt.Expression.Kind, ast.KindCallFreestandingMacroExpression)

	call := exprStmt.Expression.AsCallFreestandingMacroExpression()
	assert.Equal(t, len(call.Arguments.Nodes), 3)

	// First arg: identifier 'a'
	assert.Equal(t, call.Arguments.Nodes[0].Kind, ast.KindIdentifier)
	// Second arg: identifier 'b'
	assert.Equal(t, call.Arguments.Nodes[1].Kind, ast.KindIdentifier)
	// Third arg: string literal "c"
	assert.Equal(t, call.Arguments.Nodes[2].Kind, ast.KindStringLiteral)
}

func TestParseFreestandingMacroCallChained(t *testing.T) {
	file := parseTestSource(t, `foo!().bar;`)
	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	exprStmt := stmt.AsExpressionStatement()

	// Outer is PropertyAccessExpression
	assert.Equal(t, exprStmt.Expression.Kind, ast.KindPropertyAccessExpression)

	propAccess := exprStmt.Expression.AsPropertyAccessExpression()
	assert.Equal(t, propAccess.Name().Text(), "bar")

	// Inner is the macro call
	assert.Equal(t, propAccess.Expression.Kind, ast.KindCallFreestandingMacroExpression)
}

// --- non-null assertion tests (ensure we didn't break existing behavior) ---

func TestNonNullAssertionStillParses(t *testing.T) {
	file := parseTestSource(t, `foo!;`)
	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	exprStmt := stmt.AsExpressionStatement()
	assert.Equal(t, exprStmt.Expression.Kind, ast.KindNonNullExpression)
}

func TestNonNullFollowedByPropertyAccess(t *testing.T) {
	// foo!.bar should be NonNullExpression.bar, not a macro call
	file := parseTestSource(t, `foo!.bar;`)
	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	exprStmt := stmt.AsExpressionStatement()
	assert.Equal(t, exprStmt.Expression.Kind, ast.KindPropertyAccessExpression)

	propAccess := exprStmt.Expression.AsPropertyAccessExpression()
	assert.Equal(t, propAccess.Expression.Kind, ast.KindNonNullExpression)
}

func TestNonNullFollowedByCall(t *testing.T) {
	// foo!.bar() should be a regular call on NonNullExpression.bar
	file := parseTestSource(t, `foo!.bar();`)
	assert.Equal(t, len(file.Statements.Nodes), 1)

	stmt := file.Statements.Nodes[0]
	exprStmt := stmt.AsExpressionStatement()
	assert.Equal(t, exprStmt.Expression.Kind, ast.KindCallExpression)

	call := exprStmt.Expression.AsCallExpression()
	assert.Equal(t, call.Expression.Kind, ast.KindPropertyAccessExpression)

	propAccess := call.Expression.AsPropertyAccessExpression()
	assert.Equal(t, propAccess.Expression.Kind, ast.KindNonNullExpression)
}
