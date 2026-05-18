package internal

import (
	"reflect"
	"testing"
)

func TestEofToken(t *testing.T) {
	if Eof() != (Token{EOF, ""}) {
		t.Errorf("expected EOF token, got %v", Eof())
	}
}

func TestCharacterToken(t *testing.T) {
	if Character("a") != (Token{CHARACTER, "a"}) {
		t.Errorf("expected CHARACTER token with lexeme 'a'")
	}
}

func TestBasicLexerEmptyString(t *testing.T) {
	lexer := NewBasicLexer("")
	tokens, err := lexer.Scan()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []Token{Eof()}
	if !reflect.DeepEqual(tokens, expected) {
		t.Fatalf("expected %v, got %v", expected, tokens)
	}
}

func TestBasicLexerLiteralCharacters(t *testing.T) {
	lexer := NewBasicLexer("abc")
	tokens, err := lexer.Scan()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []Token{Character("a"), Character("b"), Character("c"), Eof()}
	if !reflect.DeepEqual(tokens, expected) {
		t.Fatalf("expected %v, got %v", expected, tokens)
	}
}

func TestExtendedLexerEmptyString(t *testing.T) {
	lexer := NewExtendedLexer("")
	tokens, err := lexer.Scan()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []Token{Eof()}
	if !reflect.DeepEqual(tokens, expected) {
		t.Fatalf("expected %v, got %v", expected, tokens)
	}
}

func TestExtendedLexerLiteralCharacters(t *testing.T) {
	lexer := NewExtendedLexer("abc")
	tokens, err := lexer.Scan()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []Token{Character("a"), Character("b"), Character("c"), Eof()}
	if !reflect.DeepEqual(tokens, expected) {
		t.Fatalf("expected %v, got %v", expected, tokens)
	}
}
