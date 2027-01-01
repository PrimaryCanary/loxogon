package parser

import (
	"loxogon/ast"
	"loxogon/internal/loxfixtures"
	"loxogon/lexer"
	"strings"
	"testing"
)

func TestCraftingInterpretersProgramsParse(t *testing.T) {
	for _, fixture := range loxfixtures.Fixtures {
		if fixture.Name == "expressions/parse.lox" || strings.HasPrefix(fixture.Name, "scanning/") {
			continue
		}
		fixture := fixture
		t.Run(fixture.Name, func(t *testing.T) {
			if fixture.Excluded != "" {
				t.Skip(fixture.Excluded)
			}

			source := fixture.Source
			if fixture.Name == "expressions/evaluate.lox" {
				source += ";" // The book's expression-only chapter omits statement punctuation.
			}
			l := lexer.New(source)
			tokens, lexErr := l.ScanTokens()
			if lexErr != nil {
				if fixture.CompileError {
					return
				}
				t.Fatalf("ScanTokens() error = %v", lexErr)
			}
			statements, parseErr := Parse(tokens)
			if fixture.CompileError {
				if parseErr == nil {
					t.Fatal("Parse() succeeded, want a compile error")
				}
				return
			}
			if parseErr != nil {
				t.Fatalf("Parse() error = %v", parseErr)
			}
			if fixture.RuntimeError && len(statements) == 0 {
				t.Fatal("runtime-error case parsed to no statements")
			}
		})
	}
}

func TestCraftingInterpretersExpressionAST(t *testing.T) {
	fixture, ok := loxfixtures.Find("expressions/parse.lox")
	if !ok {
		t.Fatal("Go test case not found: expressions/parse.lox")
	}
	if fixture.WantAst == "" {
		t.Fatal("expression fixture has no expected AST")
	}
	l := lexer.New(fixture.Source + ";")
	tokens, err := l.ScanTokens()
	if err != nil {
		t.Fatalf("ScanTokens() error = %v", err)
	}
	statements, err := Parse(tokens)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	got := ast.StmtsToString(statements)
	want := strings.ReplaceAll(fixture.WantAst, ".0", "")
	if got != want {
		t.Fatalf("AST = %q, want %q", got, want)
	}
}
