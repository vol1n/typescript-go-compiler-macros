package macroexpander_test

import (
	"testing"

	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/core"
	"github.com/microsoft/typescript-go/internal/parser"
	"github.com/microsoft/typescript-go/internal/tspath"
)

// shimCJSModule wraps a module's source code in a CommonJS-style wrapper.
func shimCJSModule(name string, mod string) string {
	return `"` + name + `": (require, module, exports) => {` + mod + `},`
}

// bundleModules creates a CommonJS bundle from a map of module names to source code.
// This replicates the internal bundling logic for testing purposes.
func bundleModules(modules map[string]string) string {
	bundle := "const modules = {"
	for k, v := range modules {
		bundle += shimCJSModule(k, v) + "\n"
	}
	bundle += "};"

	jsCache := "const moduleCache = new Map();"

	// NOTE: The cache stores mod.exports (not mod) so that cached lookups
	// return the same thing as fresh requires. This is the correct CommonJS behavior.
	jsRequire := `function require(path) {
		if (moduleCache.has(path)) {
			return moduleCache.get(path);
		}
		let mod = { exports: {} };
		const moduleFunc = modules[path];
		if (!moduleFunc) {
			throw new Error("Module not found: " + path);
		}
		moduleFunc(require, mod, mod.exports);
		moduleCache.set(path, mod.exports);
		return mod.exports;
	}`
	bundle += "\n" + jsCache
	bundle += "\n" + jsRequire
	return bundle
}

// parseSource is a helper to parse a string of TypeScript source code into an AST.
func parseSource(tb testing.TB, sourceText string) *ast.SourceFile {
	tb.Helper()
	return parseSourceWithName(tb, "/index.ts", sourceText)
}

// parseSourceWithName parses source code with a specific file name.
func parseSourceWithName(tb testing.TB, fileName string, sourceText string) *ast.SourceFile {
	tb.Helper()
	opts := ast.SourceFileParseOptions{
		FileName:         fileName,
		Path:             tspath.Path(fileName),
		JSDocParsingMode: ast.JSDocParsingModeParseForTypeErrors,
	}
	return parser.ParseSourceFile(opts, sourceText, core.GetScriptKindFromFileName(fileName))
}
