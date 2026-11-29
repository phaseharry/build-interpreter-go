package scanner

import "fmt"

type ScannerError struct {
	line    int
	message string
}

func (s *ScannerError) Error() string {
	return fmt.Sprintf("[line %d] Error: %s", s.line, s.message)
}
