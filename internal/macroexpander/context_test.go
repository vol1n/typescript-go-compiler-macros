package macroexpander_test

import (
	"context"
	"testing"

	"github.com/dop251/goja"
	"github.com/microsoft/typescript-go/internal/macroexpander"
	"gotest.tools/v3/assert"
)

func TestNewMacroExpansionContextCompilesSingleModule(t *testing.T) {
	ctx := context.Background()
	// Note: Module names must be valid JS identifiers (no dots) due to current implementation
	modules := map[string]string{
		"test": "module.exports = function() { return 42; };",
	}
	importMap := map[macroexpander.ImportMapKey]string{}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)
	assert.Assert(t, expansionCtx != nil)
	assert.Assert(t, expansionCtx.CompiledBundle != nil)
}

func TestNewMacroExpansionContextCompilesMultipleModules(t *testing.T) {
	ctx := context.Background()
	// Note: Module names must be valid JS identifiers (no dots) due to current implementation
	modules := map[string]string{
		"helper": "exports.double = function(x) { return x * 2; };",
		"main":   "var h = require('helper'); module.exports = h.double;",
	}
	importMap := map[macroexpander.ImportMapKey]string{}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)
	assert.Assert(t, expansionCtx != nil)
	assert.Assert(t, expansionCtx.CompiledBundle != nil)
}

func TestCompiledBundleCanBeRunInGoja(t *testing.T) {
	ctx := context.Background()
	// Note: Module names must be valid JS identifiers (no dots) due to current implementation
	modules := map[string]string{
		"add": "exports.add = function(a, b) { return a + b; };",
	}
	importMap := map[macroexpander.ImportMapKey]string{}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	// Create a new Goja runtime and run the compiled bundle
	vm := goja.New()
	_, err = vm.RunProgram(expansionCtx.CompiledBundle)
	assert.NilError(t, err)

	// Now we should be able to require the module
	fnVal, err := vm.RunString(`require("add").add`)
	assert.NilError(t, err)

	fn, ok := goja.AssertFunction(fnVal)
	assert.Assert(t, ok)

	result, err := fn(goja.Undefined(), vm.ToValue(20), vm.ToValue(22))
	assert.NilError(t, err)
	assert.Equal(t, result.Export(), int64(42))
}

func TestCompiledBundleCanBeReusedAcrossMultipleRuntimes(t *testing.T) {
	ctx := context.Background()
	// Note: Module names must be valid JS identifiers (no dots) due to current implementation
	modules := map[string]string{
		"counter": `
			var count = 0;
			exports.increment = function() { return ++count; };
		`,
	}
	importMap := map[macroexpander.ImportMapKey]string{}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	// Run in first VM
	vm1 := goja.New()
	_, err = vm1.RunProgram(expansionCtx.CompiledBundle)
	assert.NilError(t, err)

	fn1Val, err := vm1.RunString(`require("counter").increment`)
	assert.NilError(t, err)
	fn1, _ := goja.AssertFunction(fn1Val)

	result1, err := fn1(goja.Undefined())
	assert.NilError(t, err)
	assert.Equal(t, result1.Export(), int64(1))

	result1b, err := fn1(goja.Undefined())
	assert.NilError(t, err)
	assert.Equal(t, result1b.Export(), int64(2))

	// Run in second VM - should have fresh state
	vm2 := goja.New()
	_, err = vm2.RunProgram(expansionCtx.CompiledBundle)
	assert.NilError(t, err)

	fn2Val, err := vm2.RunString(`require("counter").increment`)
	assert.NilError(t, err)
	fn2, _ := goja.AssertFunction(fn2Val)

	result2, err := fn2(goja.Undefined())
	assert.NilError(t, err)
	assert.Equal(t, result2.Export(), int64(1)) // Fresh state, starts at 1 again
}

func TestImportToResolvedNameMapIsStored(t *testing.T) {
	ctx := context.Background()
	// Note: Module names must be valid JS identifiers (no dots) due to current implementation
	modules := map[string]string{
		"foo": "module.exports = 'foo';",
	}
	importMap := map[macroexpander.ImportMapKey]string{
		{FileName: "/src/index.ts", Specifier: "./foo.macro"}: "foo",
		{FileName: "/src/bar.ts", Specifier: "../macros/foo"}: "foo",
	}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	// Verify the import map is stored correctly
	assert.Equal(t, len(expansionCtx.ImportToResolvedName), 2)
	assert.Equal(t, expansionCtx.ImportToResolvedName[macroexpander.ImportMapKey{
		FileName: "/src/index.ts", Specifier: "./foo.macro",
	}], "foo")
	assert.Equal(t, expansionCtx.ImportToResolvedName[macroexpander.ImportMapKey{
		FileName: "/src/bar.ts", Specifier: "../macros/foo",
	}], "foo")
}

func TestEmptyModulesMapProducesValidBundle(t *testing.T) {
	ctx := context.Background()
	modules := map[string]string{}
	importMap := map[macroexpander.ImportMapKey]string{}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)
	assert.Assert(t, expansionCtx.CompiledBundle != nil)

	// Should be runnable even with no modules
	vm := goja.New()
	_, err = vm.RunProgram(expansionCtx.CompiledBundle)
	assert.NilError(t, err)
}

func TestRequireNonExistentModuleThrows(t *testing.T) {
	ctx := context.Background()
	// Note: Module names must be valid JS identifiers (no dots) due to current implementation
	modules := map[string]string{
		"exists": "module.exports = 'exists';",
	}
	importMap := map[macroexpander.ImportMapKey]string{}

	expansionCtx, err := macroexpander.NewMacroExpansionContext(ctx, modules, importMap)
	assert.NilError(t, err)

	vm := goja.New()
	_, err = vm.RunProgram(expansionCtx.CompiledBundle)
	assert.NilError(t, err)

	// Trying to require a non-existent module should throw
	_, err = vm.RunString(`require("nonexistent")`)
	assert.Assert(t, err != nil)
}
