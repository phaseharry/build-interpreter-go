package token

type TokenType int

const (
	EOF TokenType = iota

	LeftParen  // (
	RightParen // )

	LeftBrace   // {
	RightBrance // }

	Comma     // ,
	Dot       // .
	Minus     // -
	Plus      // +
	SemiColon // ;
	Star      // *
)

var tokens = map[TokenType]string{
	EOF: "EOF",

	LeftParen:  "LEFT_PAREN",
	RightParen: "RIGHT_PAREN",

	LeftBrace:   "LEFT_BRACE",
	RightBrance: "RIGHT_BRACE",

	Comma:     "COMMA",
	Dot:       "DOT",
	Minus:     "MINUS",
	Plus:      "PLUS",
	SemiColon: "SEMI_COLON",
	Star:      "STAR",
}
