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
	Equal        // =
	LessThan     // <
	GreaterThan  // >
	Slash        // /
	BangEqual    // !=
	EqualEqual   // ==
	LessEqual    // <=
	GreaterEqual // >=

	String // "{text}"
	Number // 24.245, 24.0

	Identifier // _variable variable VARIABLE vAr1able
)

var tokens = map[TokenType]string{
	EOF:          "EOF",
	LeftParen:    "LEFT_PAREN",
	RightParen:   "RIGHT_PAREN",
	LeftBrace:    "LEFT_BRACE",
	RightBrance:  "RIGHT_BRACE",
	Comma:        "COMMA",
	Dot:          "DOT",
	Minus:        "MINUS",
	Plus:         "PLUS",
	SemiColon:    "SEMICOLON",
	Star:         "STAR",
	Bang:         "BANG",
	Equal:        "EQUAL",
	LessThan:     "LESS",
	GreaterThan:  "GREATER",
	BangEqual:    "BANG_EQUAL",
	EqualEqual:   "EQUAL_EQUAL",
	LessEqual:    "LESS_EQUAL",
	GreaterEqual: "GREATER_EQUAL",
	Slash:        "SLASH",
	String:       "STRING",
	Number:       "NUMBER",
	Identifier:   "IDENTIFIER",
}
