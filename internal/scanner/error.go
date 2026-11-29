package scanner

import "fmt"

type ScannerError struct {
	line    int
	column  int
	message string
}

func (s *ScannerError) Error() string {
	return fmt.Sprintf("Scanner error: %s at line %d, column %d", s.message, s.line, s.column)
}
