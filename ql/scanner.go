package ql

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode"
)

const eof = -1

type Position struct {
	Row int
	Col int
}

func (p Position) String() string {
	return fmt.Sprintf("%d:%d", p.Row, p.Col)
}

type Scanner struct {
	reader   *bufio.Reader
	position Position
}

func NewScanner(reader io.Reader) *Scanner {
	return &Scanner{
		reader:   bufio.NewReader(reader),
		position: Position{1, 0},
	}
}

func (s *Scanner) Next() (pos Position, tok Token, lit string) {
	for {
		r := s.advance()
		if r == eof {
			return s.position, EOF, ""
		}

		switch r {
		case '\n':
			s.newLine()
		case '+':
			return s.position, Plus, "+"
		case '-':
			return s.position, Minus, "-"
		case '*':
			return s.position, Mul, "*"
		case '/':
			return s.position, Div, "/"
		case ',':
			return s.position, Comma, ","
		case '|':
			return s.position, Pipe, "|"
		case '<':
			if s.match('=') {
				return s.position, LessEqual, "<="
			}
			return s.position, Less, "<"
		case '>':
			if s.match('=') {
				return s.position, GreaterEqual, ">="
			}
			return s.position, Greater, ">"
		default:
			if unicode.IsSpace(r) {
				continue
			} else if unicode.IsDigit(r) {
				return s.scanNumber(r)
			} else if unicode.IsLetter(r) {
				// Identifier or keyword
				return s.scanIdent(r)
			} else {
				return s.position, Illegal, string(r)
			}
		}
	}
}

func (s *Scanner) advance() rune {
	r, _, err := s.reader.ReadRune()
	if err != nil {
		if err == io.EOF {
			return eof
		}
		panic(err)
	}
	s.position.Col++
	return r
}

func (s *Scanner) backup() {
	if err := s.reader.UnreadRune(); err != nil {
		panic(err)
	}
	s.position.Col--
}

func (s *Scanner) peek() rune {
	r := s.advance()
	if r != eof {
		s.backup()
	}
	return r
}

func (s *Scanner) match(expected rune) bool {
	if s.peek() != expected {
		return false
	}
	s.advance()
	return true
}

func isAlphanumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func (s *Scanner) scanNumber(first rune) (Position, Token, string) {
	start := s.position
	var buf strings.Builder
	buf.WriteRune(first)
	for {
		r := s.advance()
		if r == eof {
			return start, Int, buf.String()
		}
		if unicode.IsDigit(r) {
			buf.WriteRune(r)
		} else {
			// Non-numeric character -> end of number
			// if . we have a float on our hands
			if r == '.' {
				buf.WriteRune(r)
				for {
					// Read the decimal part
					r = s.advance()
					if r == eof {
						return start, Float, buf.String()
					} else if !unicode.IsDigit(r) {
						s.backup()
						return start, Float, buf.String()
					}
					buf.WriteRune(r)
				}
			} else {
				s.backup()
				return start, Int, buf.String()
			}
		}
	}
}

func (s *Scanner) scanIdent(first rune) (Position, Token, string) {
	start := s.position
	var buf strings.Builder
	buf.WriteRune(first)
	for {
		r := s.advance()
		if r == eof {
			return start, Lookup(buf.String()), buf.String()
		}

		if isAlphanumeric(r) {
			buf.WriteRune(r)
		} else {
			s.backup()
			return start, Lookup(buf.String()), buf.String()
		}
	}
}

func (s *Scanner) newLine() {
	s.position.Col = 0
	s.position.Row++
}
