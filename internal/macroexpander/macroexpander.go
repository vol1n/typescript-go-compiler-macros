package macroexpander

import (
	"fmt"
	"sync"

	"github.com/dop251/goja"
	"github.com/microsoft/typescript-go/internal/ast"
)

type MacroExpander struct {
	file *ast.SourceFile
	vm   *goja.Runtime
	// defaultExportMacroCache map[string]goja.Callable
	// macroCache              map[macroCacheKey]goja.Callable
	factory              *ast.NodeFactory
	importToResolvedName map[ImportMapKey]string
	macros               map[string]goja.Callable
}

func (e *MacroExpander) onCreate(node *ast.Node) {
	node.Flags |= ast.NodeFlagsSynthesized
}

func (e *MacroExpander) onUpdate(updated *ast.Node, original *ast.Node) {
	// c.SetOriginal(updated, original)
}

func (e *MacroExpander) onClone(updated *ast.Node, original *ast.Node) {
	// if ast.IsIdentifier(updated) || ast.IsPrivateIdentifier(updated) {
	// 	if autoGenerate := c.autoGenerate[original]; autoGenerate != nil {
	// 		autoGenerateCopy := *autoGenerate
	// 		c.autoGenerate[updated] = &autoGenerateCopy
	// 	}
	// }
}

func (e *MacroExpander) VisitNode(node *ast.Node, v *ast.NodeVisitor) *ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindImportMacroDeclaration:
		// load impl and cache
		decl := node.AsImportMacroDeclaration()
		resolvedModuleName := e.importToResolvedName[ImportMapKey{e.file.FileName(), decl.ModuleSpecifier.Text()}]
		importClause := decl.ImportClause.AsImportClause()
		importedDefaultAs := importClause.Name()
		if importedDefaultAs != nil {
			// writes to cache
			extractMacroFunctionAsDefaultExport(e, resolvedModuleName, importedDefaultAs.Text())
		}
		if importClause.NamedBindings == nil {
			panic("todo")
		}
		if importClause.NamedBindings.Kind == ast.KindNamespaceImport {
			// TODO: diagnostic saying this isn't allowed or allow it
			panic("TODO: Diagnostic not allowing")
		} else {
			namedBindings := importClause.NamedBindings.AsNamedImports()
			for _, node := range namedBindings.Elements.Nodes {

				importSpecifier := node.AsImportSpecifier()
				// this is safe according to ImportSpecifier declaration comments
				as := importSpecifier.Name().AsIdentifier().Text
				exportedName := importSpecifier.PropertyName
				var macroName string
				if exportedName == nil {
					macroName = as
				} else {
					macroName = exportedName.Text()
				}
				// writes to cache
				extractMacroFunction(e, resolvedModuleName, macroName, as)
			}
		}
		// remove this from the AST (this is not safe to emit, obviously)
		return nil

	case ast.KindCallFreestandingMacroExpression:
		// lookup this macro
		call := node.AsCallFreestandingMacroExpression()
		if call.Expression.Kind != ast.KindIdentifier {
			// TODO: diag here
			panic("Expected identifier for free standing macro call")
		}
		ident := call.Expression.AsIdentifier()
		f := e.macros[ident.Text]
		if f == nil {
			panic("Macro not found")
		}
		// wrap the node for JS access via Proxy
		wrappedNode := wrapNodeForJS(e.vm, node)
		result, jsError := f(goja.Undefined(), wrappedNode)
		if jsError != nil {
			panic("Macro threw a javascript error")
		}

		if exported := result.Export(); exported != nil {
			if noder, ok := exported.(interface{ AsNode() *ast.Node }); ok {
				return noder.AsNode()
			}
		}

		// reconstruct a new node from the JS object
		transformed := reconstructNode(e.factory, e.vm, result)
		return transformed
	default:
		return node.VisitEachChild(v)
	}
}

func (e *MacroExpander) NewNodeVisitor() *ast.NodeVisitor {
	var v *ast.NodeVisitor
	visit := func(node *ast.Node) *ast.Node {
		return e.VisitNode(node, v)
	}
	v = ast.NewNodeVisitor(visit, e.factory, ast.NodeVisitorHooks{
		VisitNode: e.VisitNode,
	})
	return v
}

func (e *MacroExpander) NewNodeFactory() *ast.NodeFactory {
	return ast.NewNodeFactory(ast.NodeFactoryHooks{
		OnCreate: e.onCreate,
		OnUpdate: e.onUpdate,
		OnClone:  e.onClone,
	})
}

func (e *MacroExpander) expand(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	visitor := e.NewNodeVisitor()
	expanded := visitor.Visit(node)

	return expanded
}

var macroExpanderPool = sync.Pool{
	New: func() any {
		e := &MacroExpander{}
		return e
	},
}

func getMacroExpander() *MacroExpander {
	return macroExpanderPool.Get().(*MacroExpander)
}

func putMacroExpander(e *MacroExpander) {
	*e = MacroExpander{}
	macroExpanderPool.Put(e)
}

func MacroExpandSourceFile(ctx *MacroExpansionContext, file *ast.SourceFile) *ast.SourceFile {
	if cached, ok := ctx.GetExpandedFile(file.Path()); ok {
		return cached
	}
	expander := getMacroExpander()
	defer putMacroExpander(expander)
	expander.file = file
	expander.vm = goja.New()
	expander.vm.SetFieldNameMapper(goja.UncapFieldNameMapper())
	expander.factory = expander.NewNodeFactory()
	// shim console.log()
	console := expander.vm.NewObject()
	_ = console.Set("log", func(call goja.FunctionCall) goja.Value {
		args := make([]any, 0, len(call.Arguments))
		for _, a := range call.Arguments {
			args = append(args, a.Export())
		}
		fmt.Println(args...)
		return goja.Undefined()
	})
	expander.vm.Set("console", console)
	expander.vm.RunProgram(ctx.CompiledBundle)
	expander.importToResolvedName = ctx.ImportToResolvedName
	expander.macros = make(map[string]goja.Callable)
	expanded := expander.expand(file.AsNode())
	ast.SetParentInChildren(expanded)
	ctx.SetExpandedFile(file.Path(), expanded.AsSourceFile())
	return expanded.AsSourceFile()
}
