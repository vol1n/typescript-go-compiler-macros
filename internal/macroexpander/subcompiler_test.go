package macroexpander_test

import (
	"strings"
	"testing"

	"github.com/dop251/goja"
	"gotest.tools/v3/assert"
)

// shimCJSModule and bundleModules are defined in testhelpers_test.go

func TestShimCJSModule(t *testing.T) {
	result := shimCJSModule("foo.js", "module.exports = 42;")

	assert.Assert(t, strings.Contains(result, `"foo.js"`))
	assert.Assert(t, strings.Contains(result, "require"))
	assert.Assert(t, strings.Contains(result, "module"))
	assert.Assert(t, strings.Contains(result, "exports"))
	assert.Assert(t, strings.Contains(result, "module.exports = 42;"))
}

func TestBundleModulesStructure(t *testing.T) {
	modules := map[string]string{
		"a.js": "module.exports = 'a';",
		"b.js": "module.exports = 'b';",
	}

	bundle := bundleModules(modules)

	assert.Assert(t, strings.Contains(bundle, "const modules = {"))
	assert.Assert(t, strings.Contains(bundle, `"a.js"`))
	assert.Assert(t, strings.Contains(bundle, `"b.js"`))
	assert.Assert(t, strings.Contains(bundle, "function require(path)"))
	assert.Assert(t, strings.Contains(bundle, "moduleCache"))
}

func TestBundleModulesProducesWorkingRequire(t *testing.T) {
	modules := map[string]string{
		"simple.js": "module.exports = 42;",
	}

	bundle := bundleModules(modules)

	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	result, err := vm.RunString(`require("simple.js")`)
	assert.NilError(t, err)
	assert.Equal(t, result.Export(), int64(42))
}

func TestBundleModulesNamedExports(t *testing.T) {
	modules := map[string]string{
		"named.js": "exports.foo = 'hello'; exports.bar = 123;",
	}

	bundle := bundleModules(modules)

	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	fooResult, err := vm.RunString(`require("named.js").foo`)
	assert.NilError(t, err)
	assert.Equal(t, fooResult.Export(), "hello")

	barResult, err := vm.RunString(`require("named.js").bar`)
	assert.NilError(t, err)
	assert.Equal(t, barResult.Export(), int64(123))
}

func TestBundleModulesHandlesCrossImports(t *testing.T) {
	modules := map[string]string{
		"helper.js": "exports.double = function(x) { return x * 2; };",
		"main.js":   `var helper = require("helper.js"); module.exports = helper.double(21);`,
	}

	bundle := bundleModules(modules)

	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	result, err := vm.RunString(`require("main.js")`)
	assert.NilError(t, err)
	assert.Equal(t, result.Export(), int64(42))
}

func TestBundleModulesCachesResults(t *testing.T) {
	// Module that increments a counter each time it's evaluated
	modules := map[string]string{
		"counter.js": `
			if (!globalThis.counter) globalThis.counter = 0;
			globalThis.counter++;
			module.exports = globalThis.counter;
		`,
	}

	bundle := bundleModules(modules)

	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	// First require
	result1, err := vm.RunString(`require("counter.js")`)
	assert.NilError(t, err)
	assert.Equal(t, result1.Export(), int64(1))

	// Second require should return cached value (counter should still be 1)
	result2, err := vm.RunString(`require("counter.js")`)
	assert.NilError(t, err)
	assert.Equal(t, result2.Export(), int64(1))
}

func TestBundleModulesExportFunction(t *testing.T) {
	modules := map[string]string{
		"fn.js": "module.exports = function(x) { return x + 1; };",
	}

	bundle := bundleModules(modules)

	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	// Get the function
	fnVal, err := vm.RunString(`require("fn.js")`)
	assert.NilError(t, err)

	fn, ok := goja.AssertFunction(fnVal)
	assert.Assert(t, ok, "expected a callable function")

	// Call it
	result, err := fn(goja.Undefined(), vm.ToValue(41))
	assert.NilError(t, err)
	assert.Equal(t, result.Export(), int64(42))
}

func TestBundleModulesExportNamedFunctions(t *testing.T) {
	modules := map[string]string{
		"fns.js": `
			exports.add = function(a, b) { return a + b; };
			exports.mul = function(a, b) { return a * b; };
		`,
	}

	bundle := bundleModules(modules)

	vm := goja.New()
	_, err := vm.RunString(bundle)
	assert.NilError(t, err)

	// Get the add function
	addVal, err := vm.RunString(`require("fns.js").add`)
	assert.NilError(t, err)

	addFn, ok := goja.AssertFunction(addVal)
	assert.Assert(t, ok)

	addResult, err := addFn(goja.Undefined(), vm.ToValue(2), vm.ToValue(3))
	assert.NilError(t, err)
	assert.Equal(t, addResult.Export(), int64(5))

	// Get the mul function
	mulVal, err := vm.RunString(`require("fns.js").mul`)
	assert.NilError(t, err)

	mulFn, ok := goja.AssertFunction(mulVal)
	assert.Assert(t, ok)

	mulResult, err := mulFn(goja.Undefined(), vm.ToValue(6), vm.ToValue(7))
	assert.NilError(t, err)
	assert.Equal(t, mulResult.Export(), int64(42))
}
