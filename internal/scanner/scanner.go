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
	case '=':
		// checks if next character is = so it is ==
		// otherwise it's the = (assignment operator), same for the below
		if s.match('=') {
			s.addToken(token.EqualEqual, nil)
		} else {
			s.addToken(token.Equal, nil)
		}
	case '!':
		if s.match('=') {
			s.addToken(token.BangEqual, nil)
		} else {
			s.addToken(token.Bang, nil)
		}
	case '<':
		if s.match('=') {
			s.addToken(token.LessEqual, nil)
		} else {
			s.addToken(token.LessThan, nil)
		}
	case '>':
		if s.match('=') {
			s.addToken(token.GreaterEqual, nil)
		} else {
			s.addToken(token.GreaterThan, nil)
		}
	case '/':
		// if the character right after / is also / then the rest of the line is a comment //
		// and we can skip until we see a newline \n character as the comment does not need to be tokenized
		if s.match('/') {
			for !s.isAtEnd() && s.peek() != '\n' {
				s.advance()
			}
		} else {
			s.addToken(token.Slash, nil)
		}
	// whitespace characters that gets skipped and not tokenized
	case ' ':
	case '\t':
	case '\r':
		break
	// newline gets handled differently as we need to increment the line number properly so tokens can be accurately linked to the line they are defined in
	case '\n':
		s.line += 1
		// string handling. if we encounter an opening quote ", we keep traversing the source until we see a closing quote. then we use the start -> current to get the string lexeme.
		// "{string}" (quotes included is the lexeme), while the literal would be just {string}
	case '"':
		for !s.isAtEnd() && s.peek() != '"' {
			// support multiple line strings so if we encounter a \n between the opening
			// and closing quotes, increment line number
			if s.peek() == '\n' {
				s.line++
			}
			s.advance()
		}
		// if we made it to the end of the file before we encountered a closing quote then we know that the string was not terminated properly
		if s.isAtEnd() {
			s.errs = append(s.errs, ScannerError{
				line:    s.line,
				message: "Error: Unterminated string.",
			})
			break
		}

		// peek() only keeps the current directly on the closing quote. advance one more time so the pointer points to the next character.
		// this will ensure the .addToken method will get the correct slice on the lexeme value (quotes included)
		s.advance()
		// trimming the surrounding quotes to get the actual literal
		// "{text}" -> {text} [start + 1, current - 1]
		s.addToken(token.String, s.source[s.start+1:s.current-1])
	default:
		s.errs = append(s.errs, ScannerError{
			line:    s.line,
			message: fmt.Sprintf("Unexpected character: %c", char),
		})
	}

}

// returns the character at the current pointer and advance to the current pointer to the next
func (s *Scanner) advance() byte {
	char := s.source[s.current]
	s.current += 1
	return char
}

func (s *Scanner) peek() byte {
	if s.isAtEnd() {
		return '0'
	}
	return s.source[s.current]
}

func (s *Scanner) addToken(tokenType token.TokenType, literal any) {
	// rawText is the actual string and literal is the translation of that string to something Lox can use.
	// eg. "+" is ADD in Lox as Lox will be using ADD keyword to determine additional logc
	rawText := s.source[s.start:s.current]
	s.tokens = append(s.tokens, *token.NewToken(tokenType, rawText, literal, s.line))
}

// used for scanning ahead for multi character lexemes.
// checks if the current character matches the expected character.
// if so, increment the current pointer and return true so the .scanToken
// method can use the boolean value to determine if a lexeme sequence is a particular token or not
// eg. = followed by = is the equal token ==
// but = followed by something else could just mean it's the assignment operator
func (s *Scanner) match(expected byte) bool {
	if s.isAtEnd() || s.source[s.current] != expected {
		return false
	}
	s.current++
	return true
}

func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}
