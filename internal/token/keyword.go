package token

var Keywords map[string]TokenType = map[string]TokenType{
	"class":  Class,
	"super":  Super,
	"this":   This,
	"var":    Var,
	"if":     If,
	"else":   Else,
	"true":   True,
	"false":  False,
	"for":    For,
	"while":  While,
	"fun":    Fun,
	"nil":    Nil,
	"and":    And,
	"or":     Or,
	"print":  Print,
	"return": Return,
}
