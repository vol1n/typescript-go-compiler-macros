package macroexpander

import (
	"context"
	"fmt"

	"github.com/dop251/goja"
	"github.com/microsoft/typescript-go/internal/ast"
	"strings"
)

func shimCJSModule(name string, mod string) string {
	return fmt.Sprintf("\"%s\": (require, module, exports) => {%s} ,", name, mod)
}

func bundleModules(modules map[string]string) string {
	bundle := "const modules = {"
	for k, v := range modules {
		bundle += shimCJSModule(k, v) + "\n"
	}
	bundle += "}"

	jsCache := "const moduleCache = new Map();"

	jsRequire := `function require(path) {
		if (moduleCache.has(path)) {
			return moduleCache.get(path);
		}
		let mod = { exports: {} };
		moduleCache.set(path, mod);
		const moduleFunc = modules[path];
		if (!moduleFunc) {
			throw new Error("could not find moduleFunc");
		}
		// registers exports to mod in-place
		moduleFunc(require, mod, mod.exports);
		return mod.exports;
	}`
	bundle += "\n" + jsCache
	bundle += "\n" + jsRequire
	return bundle
}

type Require = func(path string) (goja.Value, error)

func loadBundle(vm *goja.Runtime, bundle string) {
	_, err := vm.RunString(bundle)
	if err != nil {
		panic(err)
	}
}

func typescriptAstModule() string {
	var sb strings.Builder
	sb.WriteString("exports.SyntaxKind = {")
	for kind := ast.KindUnknown; kind < ast.KindCount; kind++ {
		name := kind.String()
		if strings.HasPrefix(name, "Kind") {
			name = name[4:] // Strip "Kind" prefix
		}
		sb.WriteString(fmt.Sprintf("%q: %d,", name, kind))
	}
	sb.WriteString("};")
	return sb.String()
}

func buildGojaProgram(ctx context.Context, modules map[string]string) (*goja.Program, error) {
	modules["@typescript/ast"] = typescriptAstModule()
	bundle := bundleModules(modules)

	fmt.Printf("bundled %s\n\n", bundle)

	return goja.Compile("macros", bundle, true)
}

func extractMacroFunctionAsDefaultExport(expander *MacroExpander, module string, as string) goja.Callable {
	cached, isCached := expander.macros[as]
	if isCached {
		return cached
	}
	value, err := expander.vm.RunString(fmt.Sprintf("require(\"%s\")", module))
	if err != nil {
		panic("")
	}
	jsMacro, ok := goja.AssertFunction(value)
	if !ok {
		panic("")
	}
	expander.macros[as] = jsMacro
	return jsMacro
}

func extractMacroFunction(expander *MacroExpander, module string, macro string, as string) goja.Callable {
	cached, isCached := expander.macros[as]
	if isCached {
		return cached
	}
	value, err := expander.vm.RunString(fmt.Sprintf("require(\"%s\").%s", module, macro))
	if err != nil {
		panic(fmt.Sprintf("err running %s require: %+v", fmt.Sprintf("require(\"%s\").%s", module, macro), err))
	}
	jsMacro, ok := goja.AssertFunction(value)
	if !ok {
		panic("")
	}
	expander.macros[as] = jsMacro
	return jsMacro
}
