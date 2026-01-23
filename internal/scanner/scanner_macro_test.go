package scanner_test

import (
	"testing"

	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/scanner"
	"gotest.tools/v3/assert"
)

func TestScanMacroKeyword(t *testing.T) {
	s := scanner.NewScanner()
	s.SetText("macro")

	token := s.Scan()
	assert.Equal(t, token, ast.KindMacroKeyword)
	assert.Equal(t, s.TokenText(), "macro")
}

func TestScanMacroAsPartOfIdentifier(t *testing.T) {
	s := scanner.NewScanner()
	s.SetText("macroFoo")

	token := s.Scan()
	assert.Equal(t, token, ast.KindIdentifier)
	assert.Equal(t, s.TokenText(), "macroFoo")
}

func TestScanMacroFollowedByOtherTokens(t *testing.T) {
	s := scanner.NewScanner()
	s.SetText("macro { foo }")

	token := s.Scan()
	assert.Equal(t, token, ast.KindMacroKeyword)
	assert.Equal(t, s.TokenText(), "macro")

	token = s.Scan()
	assert.Equal(t, token, ast.KindOpenBraceToken)

	token = s.Scan()
	assert.Equal(t, token, ast.KindIdentifier)
	assert.Equal(t, s.TokenText(), "foo")

	token = s.Scan()
	assert.Equal(t, token, ast.KindCloseBraceToken)
}
