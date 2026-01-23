package compiler_test

import (
	"context"
	"testing"

	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/bundled"
	"github.com/microsoft/typescript-go/internal/compiler"
	"github.com/microsoft/typescript-go/internal/core"
	"github.com/microsoft/typescript-go/internal/tsoptions"
	"github.com/microsoft/typescript-go/internal/vfs/vfstest"
	"gotest.tools/v3/assert"
)

func TestMacroExpansionIntegration(t *testing.T) {
	t.Parallel()

	if !bundled.Embedded {
		t.Skip("bundled files are not embedded")
	}

	fs := vfstest.FromMap[any](nil, false /*useCaseSensitiveFileNames*/)
	fs = bundled.WrapFS(fs)

	// Source file with macro import and usage
	_ = fs.WriteFile("c:/project/src/index.ts", `
import macro { unwrap } from "./unwrap.macro";
const x = unwrap!(42);
const y = unwrap!("hello");
`, false)

	// Macro file - TypeScript that exports the macro function
	_ = fs.WriteFile("c:/project/src/unwrap.macro.ts", `
export function unwrap(node: any) {
	// Return the first argument of the macro call
	if (node.Arguments && node.Arguments.Nodes && node.Arguments.Nodes.length > 0) {
		return node.Arguments.Nodes[0];
	}
	return node;
}
`, false)

	opts := core.CompilerOptions{
		Target: core.ScriptTargetESNext,
		Module: core.ModuleKindESNext,
	}

	program := compiler.NewProgram(compiler.ProgramOptions{
		Config: &tsoptions.ParsedCommandLine{
			ParsedConfig: &core.ParsedOptions{
				FileNames:       []string{"c:/project/src/index.ts"},
				CompilerOptions: &opts,
			},
		},
		Host: compiler.NewCompilerHost("c:/project/src", fs, bundled.LibPath(), nil, nil),
	})

	// Get the source file before expansion
	indexFile := program.GetSourceFileByPath("c:/project/src/index.ts")
	assert.Assert(t, indexFile != nil, "expected to find index.ts")

	// Verify macro imports were parsed
	assert.Equal(t, len(indexFile.MacroImports()), 1)
	assert.Equal(t, indexFile.MacroImports()[0].Text(), "./unwrap.macro")

	// Trigger macro expansion
	ctx := context.Background()
	_ = program.GetMacroExpansionDiagnostics(ctx, nil)

	// Get the file again (should be expanded now)
	expandedFile := program.GetSourceFileByPath("c:/project/src/index.ts")
	assert.Assert(t, expandedFile != nil, "expected to find expanded index.ts")

	// Find variable statements and verify the initializers were transformed
	var varStmts []*ast.Node
	for _, stmt := range expandedFile.Statements.Nodes {
		if stmt.Kind == ast.KindVariableStatement {
			varStmts = append(varStmts, stmt)
		}
	}

	// Should have 2 variable statements (const x and const y)
	assert.Equal(t, len(varStmts), 2, "expected 2 variable statements after expansion")

	// First variable: const x = 42 (was unwrap!(42))
	varDecl1 := varStmts[0].AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes[0]
	init1 := varDecl1.AsVariableDeclaration().Initializer
	assert.Equal(t, init1.Kind, ast.KindNumericLiteral, "expected numeric literal for x, got %s", init1.Kind)

	// Second variable: const y = "hello" (was unwrap!("hello"))
	varDecl2 := varStmts[1].AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes[0]
	init2 := varDecl2.AsVariableDeclaration().Initializer
	assert.Equal(t, init2.Kind, ast.KindStringLiteral, "expected string literal for y, got %s", init2.Kind)
}

func TestMacroExpansionRemovesMacroImports(t *testing.T) {
	t.Parallel()

	if !bundled.Embedded {
		t.Skip("bundled files are not embedded")
	}

	fs := vfstest.FromMap[any](nil, false)
	fs = bundled.WrapFS(fs)

	_ = fs.WriteFile("c:/project/src/index.ts", `
import macro { noop } from "./noop.macro";
import { something } from "./other";
const x = 1;
`, false)

	_ = fs.WriteFile("c:/project/src/noop.macro.ts", `
export function noop(node: any) {
	return node;
}
`, false)

	_ = fs.WriteFile("c:/project/src/other.ts", `
export const something = 42;
`, false)

	opts := core.CompilerOptions{
		Target: core.ScriptTargetESNext,
		Module: core.ModuleKindESNext,
	}

	program := compiler.NewProgram(compiler.ProgramOptions{
		Config: &tsoptions.ParsedCommandLine{
			ParsedConfig: &core.ParsedOptions{
				FileNames:       []string{"c:/project/src/index.ts"},
				CompilerOptions: &opts,
			},
		},
		Host: compiler.NewCompilerHost("c:/project/src", fs, bundled.LibPath(), nil, nil),
	})

	// Before expansion
	indexFile := program.GetSourceFileByPath("c:/project/src/index.ts")
	assert.Assert(t, indexFile != nil)

	// Count statements before
	var macroImportsBefore int
	var regularImportsBefore int
	for _, stmt := range indexFile.Statements.Nodes {
		if stmt.Kind == ast.KindImportMacroDeclaration {
			macroImportsBefore++
		}
		if stmt.Kind == ast.KindImportDeclaration {
			regularImportsBefore++
		}
	}
	assert.Equal(t, macroImportsBefore, 1, "expected 1 macro import before expansion")
	assert.Equal(t, regularImportsBefore, 1, "expected 1 regular import before expansion")

	// Trigger macro expansion
	ctx := context.Background()
	_ = program.GetMacroExpansionDiagnostics(ctx, nil)

	// After expansion
	expandedFile := program.GetSourceFileByPath("c:/project/src/index.ts")

	// Count statements after
	var macroImportsAfter int
	var regularImportsAfter int
	for _, stmt := range expandedFile.Statements.Nodes {
		if stmt.Kind == ast.KindImportMacroDeclaration {
			macroImportsAfter++
		}
		if stmt.Kind == ast.KindImportDeclaration {
			regularImportsAfter++
		}
	}

	// Macro imports should be removed, regular imports preserved
	assert.Equal(t, macroImportsAfter, 0, "expected macro imports to be removed after expansion")
	assert.Equal(t, regularImportsAfter, 1, "expected regular imports to be preserved")
}

func TestMacroExpansionWithNoMacros(t *testing.T) {
	t.Parallel()

	if !bundled.Embedded {
		t.Skip("bundled files are not embedded")
	}

	fs := vfstest.FromMap[any](nil, false)
	fs = bundled.WrapFS(fs)

	_ = fs.WriteFile("c:/project/src/index.ts", `
const x = 42;
const y = "hello";
`, false)

	opts := core.CompilerOptions{
		Target: core.ScriptTargetESNext,
		Module: core.ModuleKindESNext,
	}

	program := compiler.NewProgram(compiler.ProgramOptions{
		Config: &tsoptions.ParsedCommandLine{
			ParsedConfig: &core.ParsedOptions{
				FileNames:       []string{"c:/project/src/index.ts"},
				CompilerOptions: &opts,
			},
		},
		Host: compiler.NewCompilerHost("c:/project/src", fs, bundled.LibPath(), nil, nil),
	})

	// Should not panic or error when there are no macros
	ctx := context.Background()
	diags := program.GetMacroExpansionDiagnostics(ctx, nil)

	// No diagnostics expected
	assert.Equal(t, len(diags), 0, "expected no diagnostics for file without macros")

	// File should be unchanged
	indexFile := program.GetSourceFileByPath("c:/project/src/index.ts")
	assert.Assert(t, indexFile != nil)
	assert.Equal(t, len(indexFile.Statements.Nodes), 2)
}
