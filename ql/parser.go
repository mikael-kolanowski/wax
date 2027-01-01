package ql

import (
	"fmt"
	"io"
	"strconv"
)

type Parser struct {
	s   *Scanner
	buf struct {
		tok Token
		lit string
		pos Position
		n   int
	}
}

type Query struct {
	Table string
	Nodes []PlanNode
}

type PlanNode interface {
	node()
}

type LimitNode struct {
	Limit int
}

func (LimitNode) node() {}

func NewParser(r io.Reader) *Parser {
	return &Parser{s: NewScanner(r)}
}

func unexpectedToken(pos Position, expected Token, actual string) error {
	return fmt.Errorf("%v: unexpected token, expected %v, found %s", pos, expected, actual)
}

func (p *Parser) scan() (pos Position, tok Token, lit string) {
	// If we have a token on the buffer, return it
	if p.buf.n != 0 {
		return p.buf.pos, p.buf.tok, p.buf.lit
	}

	// Otherwise, read the next token
	pos, tok, lit = p.s.Next()

	// Save the token in case we need to backtrack
	p.buf.pos, p.buf.tok, p.buf.lit = pos, tok, lit

	return
}

func (p *Parser) unscan() {
	p.buf.n = 1
}

func (p *Parser) expect(t Token, errf func(Position, Token, string) error) error {
	if pos, tok, lit := p.scan(); tok != t {
		return errf(pos, t, lit)
	}
	return nil
}

func (p *Parser) Parse() (Query, error) {
	if pos, tok, lit := p.scan(); tok != Ident {
		return Query{}, unexpectedToken(pos, Ident, lit)
	}

	var query Query
	query.Table = p.buf.lit

	for {
		pos, tok, lit := p.scan()
		if tok == EOF {
			return query, nil
		} else if tok != Pipe {
			return Query{}, unexpectedToken(pos, Pipe, lit)
		}

		operator, err := p.operator()
		if err != nil {
			return Query{}, err
		}

		query.Nodes = append(query.Nodes, operator)
	}
}

func (p *Parser) operator() (PlanNode, error) {
	pos, tok, lit := p.scan()
	switch tok {
	case Limit:
		return p.limit()
	default:
		return nil, fmt.Errorf("%v: expected operator, got %s", pos, lit)
	}

}

func (p *Parser) limit() (LimitNode, error) {
	pos, tok, lit := p.scan()
	if tok != Int {
		return LimitNode{}, fmt.Errorf("%v: expected an integer, got %s", pos, lit)
	}

	limit, _ := strconv.Atoi(lit)
	return LimitNode{limit}, nil
}
