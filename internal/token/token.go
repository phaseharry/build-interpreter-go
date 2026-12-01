package token

import (
	"fmt"
	"math"
	"strconv"
)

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
	} else if t.tokenType == Number {
		float := t.literal.(float64)
		// Whole numbers get exactly one decimal place: 64 -> "64.0".
		// Numbers with a fractional part keep all their digits: 1234.1234 -> "1234.1234"
		if float == math.Trunc(float) {
			literal = strconv.FormatFloat(float, 'f', 1, 64)
		} else {
			literal = strconv.FormatFloat(float, 'f', -1, 64)
		}
	}

	return fmt.Sprintf("%s %s %s", tokenType, t.lexeme, literal)
}
