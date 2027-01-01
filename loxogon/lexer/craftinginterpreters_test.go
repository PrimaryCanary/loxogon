package lexer

import (
	"fmt"
	"loxogon/internal/loxfixtures"
	"strconv"
	"strings"
	"testing"
)

func TestCraftingInterpretersScanning(t *testing.T) {
	for _, fixture := range loxfixtures.Fixtures {
		if !strings.HasPrefix(fixture.Name, "scanning/") {
			continue
		}

		t.Run(fixture.Name, func(t *testing.T) {
			l := New(fixture.Source)
			got, err := l.ScanTokens()
			if err != nil {
				t.Fatalf("ScanTokens() error = %v", err)
			}
			if len(got) != len(fixture.WantTokens) {
				t.Fatalf("token count = %d, want %d", len(got), len(fixture.WantTokens))
			}
			for i, want := range fixture.WantTokens {
				gotToken := got[i]
				if gotToken.Kind.String() != want.Kind || gotToken.Lexeme != want.Lexeme {
					t.Errorf("token %d = %s %q, want %s %q", i, gotToken.Kind, gotToken.Lexeme, want.Kind, want.Lexeme)
					continue
				}
				if want.Nil {
					if gotToken.Literal != nil {
						t.Errorf("token %d literal = %#v, want nil", i, gotToken.Literal)
					}
					continue
				}
				if want.Kind == "NUMBER" {
					value, err := strconv.ParseFloat(want.Literal, 64)
					if err != nil {
						t.Fatalf("invalid Go test expectation for token %d: %v", i, err)
					}
					if gotValue, ok := gotToken.Literal.(float64); !ok || gotValue != value {
						t.Errorf("token %d literal = %#v, want %v", i, gotToken.Literal, value)
					}
				} else if gotValue := fmt.Sprint(gotToken.Literal); gotValue != want.Literal {
					t.Errorf("token %d literal = %q, want %q", i, gotValue, want.Literal)
				}
			}
		})
	}
}

func TestCraftingInterpretersUnexpectedCharacter(t *testing.T) {
	fixture, ok := loxfixtures.Find("unexpected_character.lox")
	if !ok {
		t.Fatal("Go test case not found: unexpected_character.lox")
	}
	if !fixture.CompileError {
		t.Fatal("unexpected_character fixture must expect a compile error")
	}
	l := New(fixture.Source)
	if _, err := l.ScanTokens(); err == nil {
		t.Fatal("ScanTokens() succeeded for unexpected_character fixture")
	}
}
