package parser_test

import (
	"testing"

	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/core"
	"github.com/microsoft/typescript-go/internal/parser"
	"github.com/microsoft/typescript-go/internal/tspath"
	"gotest.tools/v3/assert"
)

func parseForReferences(tb testing.TB, sourceText string) *ast.SourceFile {
	tb.Helper()
	fileName := "/index.ts"
	opts := ast.SourceFileParseOptions{
		FileName:         fileName,
		Path:             tspath.Path(fileName),
		JSDocParsingMode: ast.JSDocParsingModeParseForTypeErrors,
	}
	return parser.ParseSourceFile(opts, sourceText, core.GetScriptKindFromFileName(fileName))
}

func TestMacroImportPopulatesMacroImports(t *testing.T) {
	file := parseForReferences(t, `import macro { x } from "./x.macro";`)

	assert.Equal(t, len(file.MacroImports()), 1)
	assert.Equal(t, file.MacroImports()[0].Text(), "./x.macro")

	assert.Equal(t, len(file.Imports()), 0)
}

func TestRegularImportPopulatesImports(t *testing.T) {
	file := parseForReferences(t, `import { x } from "./x";`)

	assert.Equal(t, len(file.Imports()), 1)
	assert.Equal(t, file.Imports()[0].Text(), "./x")

	assert.Equal(t, len(file.MacroImports()), 0)
}

func TestMixedImportsSeparated(t *testing.T) {
	file := parseForReferences(t, `
import { foo } from "./foo";
import macro { bar } from "./bar.macro";
import { baz } from "./baz";
import macro { qux } from "./qux.macro";
`)

	// Regular imports
	assert.Equal(t, len(file.Imports()), 2)
	assert.Equal(t, file.Imports()[0].Text(), "./foo")
	assert.Equal(t, file.Imports()[1].Text(), "./baz")

	// Macro imports
	assert.Equal(t, len(file.MacroImports()), 2)
	assert.Equal(t, file.MacroImports()[0].Text(), "./bar.macro")
	assert.Equal(t, file.MacroImports()[1].Text(), "./qux.macro")
}

func TestMultipleMacroImports(t *testing.T) {
	file := parseForReferences(t, `
import macro { a } from "./a.macro";
import macro { b } from "./b.macro";
import macro { c } from "./c.macro";
`)

	assert.Equal(t, len(file.MacroImports()), 3)
	assert.Equal(t, file.MacroImports()[0].Text(), "./a.macro")
	assert.Equal(t, file.MacroImports()[1].Text(), "./b.macro")
	assert.Equal(t, file.MacroImports()[2].Text(), "./c.macro")

	assert.Equal(t, len(file.Imports()), 0)
}

func TestImportTypeDoesNotGoToMacroImports(t *testing.T) {
	file := parseForReferences(t, `import type { Foo } from "./foo";`)

	assert.Equal(t, len(file.Imports()), 1)
	assert.Equal(t, file.Imports()[0].Text(), "./foo")

	assert.Equal(t, len(file.MacroImports()), 0)
}

func TestDynamicImportDoesNotGoToMacroImports(t *testing.T) {
	file := parseForReferences(t, `const x = import("./foo");`)

	assert.Equal(t, len(file.Imports()), 1)
	assert.Equal(t, file.Imports()[0].Text(), "./foo")

	assert.Equal(t, len(file.MacroImports()), 0)
}
