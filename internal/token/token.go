package token

import "fmt"

type Token struct {
	tokenType TokenType
	lexeme    string
	literal   any
	line      int
}

func NewToken(tokenType TokenType, lexeme string, literal any, line int) *Token {
	return &Token{
		tokenType,
		lexeme,
		literal,
		line,
	}
}

func (t *Token) ToString() string {
	tokenType, _ := tokens[t.tokenType]
	// converting literal to a string for printing purposes so nil can be remapped as null to pass expected tests
	literal := "null"
	if t.literal != nil {
		literal = fmt.Sprint(t.literal)
	}

	return fmt.Sprintf("%s %s %s", tokenType, t.lexeme, literal)

}
