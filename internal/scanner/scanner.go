package scanner

import (
	"fmt"

	"github.com/codecrafters-io/interpreter-starter-go/internal/token"
)

type Scanner struct {
	source string
	// start & current are needed to handle lexemes that are multiple characters long such as "var" keyword
	start   int // points to the current lexeme being scanned.
	current int // points at the current character being considered
	line    int // used for generating metadata about each token & any errors that may occur

	tokens []token.Token
	errs   []ScannerError
}

func NewScanner(source string) *Scanner {
	return &Scanner{
		source:  source,
		start:   0,
		current: 0,
		line:    1,
	}

}

func (s *Scanner) Scan() ([]token.Token, []ScannerError) {
	for !s.isAtEnd() {
		// every iteration of this loop is the start of a new token so update s.start to current pointer and start a scan of a new token
		s.start = s.current
		s.scanToken()
	}
	// always append the EOF token at the end of a file scan
	s.tokens = append(s.tokens, *token.NewToken(token.EOF, "", nil, s.line))
	return s.tokens, s.errs
}

func (s *Scanner) scanToken() {
	char := s.advance()
	switch char {
	// go has breaks on default so no need to add to cases
	case '(':
		s.addToken(token.LeftParen, nil)
	case ')':
		s.addToken(token.RightParen, nil)
	case '{':
		s.addToken(token.LeftBrace, nil)
	case '}':
		s.addToken(token.RightBrance, nil)
	case ',':
		s.addToken(token.Comma, nil)
	case '.':
		s.addToken(token.Dot, nil)
	case '-':
		s.addToken(token.Minus, nil)
	case '+':
		s.addToken(token.Plus, nil)
	case ';':
		s.addToken(token.SemiColon, nil)
	case '*':
		s.addToken(token.Star, nil)
	default:
		s.errs = append(s.errs, ScannerError{
			line:    s.line,
			column:  s.current, // using 1-based index so s.current will point to current column
			message: fmt.Sprintf("Unexpected character %c", char),
		})
	}

}

// returns the character at the current pointer and advance to the current pointer to the next
func (s *Scanner) advance() byte {
	char := s.source[s.current]
	s.current += 1
	return char
}

func (s *Scanner) addToken(tokenType token.TokenType, literal any) {
	// rawText is the actual string and literal is the translation of that string to something Lox can use.
	// eg. "+" is ADD in Lox as Lox will be using ADD keyword to determine additional logc
	rawText := s.source[s.start:s.current]
	s.tokens = append(s.tokens, *token.NewToken(tokenType, rawText, literal, s.line))
}

func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}
