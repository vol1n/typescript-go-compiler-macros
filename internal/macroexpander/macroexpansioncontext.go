package macroexpander

import (
	"context"
	"sync"

	"github.com/dop251/goja"
	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/tspath"
)

type macroCacheKey struct {
	module, macroName string
}

type ImportMapKey struct {
	FileName, Specifier string
}

type MacroExpansionContext struct {
	CompiledBundle       *goja.Program
	ImportToResolvedName map[ImportMapKey]string
	MacroExpandedFiles   map[tspath.Path]*ast.SourceFile
	mu                   sync.Mutex
}

func (c *MacroExpansionContext) SetExpandedFile(path tspath.Path, file *ast.SourceFile) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.MacroExpandedFiles[path] = file
}

func (c *MacroExpansionContext) GetExpandedFile(path tspath.Path) (*ast.SourceFile, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	file, ok := c.MacroExpandedFiles[path]
	return file, ok
}

// func (c *MacroExpansionContext)

func NewMacroExpansionContext(ctx context.Context, compiledModules map[string]string, importToResolvedName map[ImportMapKey]string) (*MacroExpansionContext, error) {
	c := &MacroExpansionContext{}
	var err error
	c.CompiledBundle, err = buildGojaProgram(ctx, compiledModules)
	c.ImportToResolvedName = importToResolvedName
	c.MacroExpandedFiles = make(map[tspath.Path]*ast.SourceFile)
	return c, err
}
