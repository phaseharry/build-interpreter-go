package token

type TokenType int

const (
	EOF TokenType = iota

	LeftParen  // (
	RightParen // )

	LeftBrace   // {
	RightBrance // }
)

var tokens = map[TokenType]string{
	EOF: "EOF",

	LeftParen:  "LEFT_PAREN",
	RightParen: "RIGHT_PAREN",

	LeftBrace:   "LEFT_BRACE",
	RightBrance: "RIGHT_BRACE",
}
