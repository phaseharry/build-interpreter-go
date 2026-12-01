package token

type TokenType int

const (
	EOF TokenType = iota

	// single character lexemes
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

	// ambigous character lexemes. depends on the direct character after it to determine what token it is actually referring to
	Bang         // !
	Assignment   // =
	LessThan     // <
	GreaterThan  // >
	BangEqual    // !=
	EqualEqual   // ==
	LessEqual    // <=
	GreaterEqual // >=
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
	SemiColon: "SEMICOLON",
	Star:      "STAR",

	Bang:         "BANG",
	Assignment:   "ASSIGNMENT",
	LessThan:     "LESS_THAN",
	GreaterThan:  "GREATER_THAN",
	BangEqual:    "BANG_EQUAL",
	EqualEqual:   "EQUAL_EQUAL",
	LessEqual:    "LESS_EQUAL",
	GreaterEqual: "GREATER_EQUAL",
}
