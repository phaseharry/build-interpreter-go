package scanner

import (
	"fmt"
	"strconv"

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
	switch {
	// go has breaks on default so no need to add to cases
	case char == '(':
		s.addToken(token.LeftParen, nil)
	case char == ')':
		s.addToken(token.RightParen, nil)
	case char == '{':
		s.addToken(token.LeftBrace, nil)
	case char == '}':
		s.addToken(token.RightBrance, nil)
	case char == ',':
		s.addToken(token.Comma, nil)
	case char == '.':
		s.addToken(token.Dot, nil)
	case char == '-':
		s.addToken(token.Minus, nil)
	case char == '+':
		s.addToken(token.Plus, nil)
	case char == ';':
		s.addToken(token.SemiColon, nil)
	case char == '*':
		s.addToken(token.Star, nil)
	case char == '=':
		// checks if next character is = so it is ==
		// otherwise it's the = (assignment operator), same for the below
		if s.match('=') {
			s.addToken(token.EqualEqual, nil)
		} else {
			s.addToken(token.Equal, nil)
		}
	case char == '!':
		if s.match('=') {
			s.addToken(token.BangEqual, nil)
		} else {
			s.addToken(token.Bang, nil)
		}
	case char == '<':
		if s.match('=') {
			s.addToken(token.LessEqual, nil)
		} else {
			s.addToken(token.LessThan, nil)
		}
	case char == '>':
		if s.match('=') {
			s.addToken(token.GreaterEqual, nil)
		} else {
			s.addToken(token.GreaterThan, nil)
		}
	case char == '/':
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
	case char == ' ':
	case char == '\t':
	case char == '\r':
		break
	// newline gets handled differently as we need to increment the line number properly so tokens can be accurately linked to the line they are defined in
	case char == '\n':
		s.line += 1
		// string handling. if we encounter an opening quote ", we keep traversing the source until we see a closing quote. then we use the start -> current to get the string lexeme.
		// "{string}" (quotes included is the lexeme), while the literal would be just {string}
	case char == '"':
		s.string()
	case s.isDigit(char):
		s.number()
	case s.isAlpha(char):
		s.identifer()
	default:
		s.errs = append(s.errs, ScannerError{
			line:    s.line,
			message: fmt.Sprintf("Unexpected character: %c", char),
		})
	}
}

func (s *Scanner) number() {
	for s.isDigit(s.peek()) {
		s.advance()
	}

	// look for the fraction part to see if it exists.
	// ie. 25.45
	// need to peak after the . to see if a digit direct follows it making it a decimal.
	// otherwise it could be a method that's running on the number.
	// ie. 25.24.toString() or 25.toString() // valid in Lox
	if s.peek() == '.' && s.isDigit(s.peekNext()) {
		// advance pass the fractional divide if the character after it is a digit
		s.advance()

		// if there was a fractional and there's digits after, keep iterating until there's no more digits after
		for s.isDigit(s.peek()) {
			s.advance()
		}
	}

	literal, err := strconv.ParseFloat(s.source[s.start:s.current], 64)
	if err != nil {
		s.errs = append(s.errs, ScannerError{
			line:    s.line,
			message: fmt.Sprintf("Unable to parse number to a float64, %s", err.Error()),
		})
		return
	}

	s.addToken(token.Number, literal)
}

// string handling. if we encounter an opening quote ", we keep traversing the source until we see a closing quote. then we use the start -> current to get the string lexeme.
// "{string}" (quotes included is the lexeme), while the literal would be just {string}
func (s *Scanner) string() {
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
			message: "Unterminated string.",
		})
		return
	}

	// peek() only keeps the current directly on the closing quote. advance one more time so the pointer points to the next character.
	// this will ensure the .addToken method will get the correct slice on the lexeme value (quotes included)
	s.advance()
	// trimming the surrounding quotes to get the actual literal
	// "{text}" -> {text} [start + 1, current - 1]
	s.addToken(token.String, s.source[s.start+1:s.current-1])
}

// used for scanning through an identifier. triggered only if the starting character
func (s *Scanner) identifer() {
	for s.isAlphaNumeric(s.peek()) {
		s.advance()
	}

	tokenType := token.Identifier
	// check if the rawText is a keyword. if it exists, assign text to the keyword type
	rawText := s.source[s.start:s.current]
	if keywordTokenType, ok := token.Keywords[rawText]; ok {
		tokenType = keywordTokenType
	}

	s.addToken(tokenType, nil)
}

// returns the character at the current pointer and advance to the current pointer to the next
func (s *Scanner) advance() byte {
	char := s.source[s.current]
	s.current += 1
	return char
}

func (s *Scanner) peek() byte {
	if s.isAtEnd() {
		return '\x00'
	}
	return s.source[s.current]
}

// used to peek at the character after the current pointer.
func (s *Scanner) peekNext() byte {
	if s.current+1 >= len(s.source) {
		return '\x00'
	}
	return s.source[s.current+1]
}

func (s *Scanner) isAlphaNumeric(char byte) bool {
	return s.isAlpha(char) || s.isDigit(char)
}

// used to determine if the starting character of an identifier / keyword token is valid or not
// as a-z, A-Z, and _ are the only valid starting characters for variables
func (s *Scanner) isAlpha(char byte) bool {
	return (char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z') ||
		char == '_'
}

func (s *Scanner) isDigit(char byte) bool {
	return char >= '0' && char <= '9'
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
