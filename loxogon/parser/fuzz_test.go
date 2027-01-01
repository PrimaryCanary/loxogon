package parser

import (
	"loxogon/internal/loxfixtures"
	"loxogon/lexer"
	"testing"
)

// FuzzParse checks that arbitrary source text can be lexed and parsed without
// panicking. Syntax errors are expected for fuzz-generated input.
func FuzzParse(f *testing.F) {
	for _, source := range []string{
		"print 1 + 2;",
		"fun add(a, b) { return a + b; } print add(2, 3);",
		"for (var i = 0; i < 3; i = i + 1) print i;",
		"",
		"\"unterminated string",
		"var = ; }",
	} {
		f.Add(source)
	}

	for _, name := range []string{
		"assignment/associativity.lox",
		"assignment/grouping.lox",
		"expressions/parse.lox",
		"for/syntax.lox",
		"function/recursion.lox",
		"logical_operator/and.lox",
		"logical_operator/or.lox",
		"return/in_function.lox",
		"variable/shadow_local.lox",
	} {
		fixture, ok := loxfixtures.Find(name)
		if !ok {
			f.Fatalf("missing fuzz seed fixture %q", name)
		}
		source := fixture.Source
		if name == "expressions/parse.lox" {
			source += ";" // That book chapter leaves off statement punctuation.
		}
		f.Add(source)
	}

	f.Fuzz(func(t *testing.T, source string) {
		// Keep one generated case bounded so fuzzing stays useful on large inputs.
		if len(source) > 1<<20 {
			t.Skip()
		}

		l := lexer.New(source)
		tokens, err := l.ScanTokens()
		if err != nil {
			return // Invalid source is an ordinary result, not a fuzz failure.
		}
		_, _ = Parse(tokens)
	})
}
