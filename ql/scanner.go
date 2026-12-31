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
				s.backup()
				return s.scanNumber()
			} else if unicode.IsLetter(r) {
				// Identifier or keyword
				s.backup()
				return s.scanIdent()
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

func (s *Scanner) scanNumber() (Position, Token, string) {
	var buf strings.Builder
	for {
		r := s.advance()
		if r == eof {
			return s.position, Int, buf.String()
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
						return s.position, Float, buf.String()
					} else if !unicode.IsDigit(r) {
						s.backup()
						return s.position, Float, buf.String()
					}
					buf.WriteRune(r)
				}
			} else {
				s.backup()
				return s.position, Int, buf.String()
			}
		}
	}
}

func (s *Scanner) scanIdent() (Position, Token, string) {
	var buf strings.Builder
	for {
		r := s.advance()
		if r == eof {
			return s.position, Lookup(buf.String()), buf.String()
		}

		if unicode.IsLetter(r) {
			buf.WriteRune(r)
		} else {
			s.backup()
			return s.position, Lookup(buf.String()), buf.String()
		}
	}
}

func (s *Scanner) newLine() {
	s.position.Col = 0
	s.position.Row++
}
