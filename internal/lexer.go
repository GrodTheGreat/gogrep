package internal

type TokenType int

const (
	EOF TokenType = iota
	CHARACTER
)

type Token struct {
	tokenType TokenType
	lexeme    string
}

func Eof() Token {
	return Token{EOF, ""}
}

func Character(lexeme string) Token {
	return Token{CHARACTER, lexeme}
}

type Lexer interface {
	Scan() ([]Token, error)
}

type BasicGrammarLexer struct {
	pattern string
	tokens  []Token
	current int
}

func NewBasicLexer(pattern string) *BasicGrammarLexer {
	return &BasicGrammarLexer{pattern, make([]Token, 0), 0}
}

func (l *BasicGrammarLexer) Scan() ([]Token, error) {
	for !l.isAtEnd() {
		c := string(l.pattern[l.current])
		l.tokens = append(l.tokens, Character(c))
		l.current++
	}
	l.tokens = append(l.tokens, Eof())
	return l.tokens, nil
}

func (l *BasicGrammarLexer) isAtEnd() bool {
	return l.current >= len(l.pattern)
}

type ExtendedGrammarLexer struct {
	pattern string
	tokens  []Token
	current int
}

func NewExtendedLexer(pattern string) *ExtendedGrammarLexer {
	return &ExtendedGrammarLexer{pattern, make([]Token, 0), 0}
}

func (l *ExtendedGrammarLexer) Scan() ([]Token, error) {
	for !l.isAtEnd() {
		c := string(l.pattern[l.current])
		l.tokens = append(l.tokens, Character(c))
		l.current++
	}
	l.tokens = append(l.tokens, Eof())
	return l.tokens, nil
}

func (l *ExtendedGrammarLexer) isAtEnd() bool {
	return l.current >= len(l.pattern)
}
