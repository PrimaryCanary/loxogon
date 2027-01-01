package interpreter

import (
	"loxogon/internal/loxfixtures"
	"loxogon/lexer"
	"loxogon/parser"
	"strings"
	"testing"
)

func TestCraftingInterpretersPrograms(t *testing.T) {
	for _, fixture := range loxfixtures.Fixtures {
		if strings.HasPrefix(fixture.Name, "scanning/") || fixture.Name == "expressions/parse.lox" {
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
			tokens, err := l.ScanTokens()
			if err != nil {
				if fixture.CompileError {
					return
				}
				t.Fatalf("ScanTokens() error = %v", err)
			}
			statements, err := parser.Parse(tokens)
			if fixture.CompileError {
				if err == nil {
					t.Fatal("Parse() succeeded, want a compile error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			var stdout strings.Builder
			i := NewWithWriter(&stdout)
			for _, statement := range statements {
				err = i.EvaluateStmt(statement)
				if err != nil {
					break
				}
			}
			if fixture.RuntimeError {
				if err == nil {
					t.Fatal("program completed, want a runtime error")
				}
			} else if err != nil {
				t.Fatalf("program returned unexpected error: %v", err)
			}
			if got := stdout.String(); got != fixture.WantOutput {
				t.Errorf("stdout = %q, want %q", got, fixture.WantOutput)
			}
			if fixture.WantValue != "" {
				if got := i.LastExpr.String(); got != fixture.WantValue {
					t.Errorf("last expression = %q, want %q", got, fixture.WantValue)
				}
			}
		})
	}
}
