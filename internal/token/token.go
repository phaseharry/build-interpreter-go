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
	return fmt.Sprintf("%s %s %v", tokenType, t.lexeme, t.literal)

}
