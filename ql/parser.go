package ql

import (
	"fmt"
	"io"
	"slices"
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

type SortNode struct {
	Column    string
	Ascending bool
}

type ProjectNode struct {
	Columns []string
}

func (ProjectNode) node() {}
func (LimitNode) node()   {}
func (SortNode) node()    {}

func NewParser(r io.Reader) *Parser {
	return &Parser{s: NewScanner(r)}
}

func unexpectedToken(pos Position, expected Token, actual string) error {
	return fmt.Errorf("%v: unexpected token, expected %v, found %s", pos, expected, actual)
}

func (p *Parser) scan() (pos Position, tok Token, lit string) {
	// If we have a token on the buffer, return it
	if p.buf.n != 0 {
		p.buf.n = 0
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

func (p *Parser) expect(t Token, errf func(Position, Token, string) error) (string, error) {
	pos, tok, lit := p.scan()
	if t != tok {
		return lit, errf(pos, t, lit)
	}
	return lit, nil
}

func (p *Parser) accept(want ...Token) (Token, bool) {
	_, tok, _ := p.scan()
	if slices.Contains(want, tok) {
		return tok, true
	}
	p.unscan()
	return tok, false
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
	case Project:
		return p.project()
	case Limit:
		return p.limit()
	case Sort:
		return p.sort()
	default:
		return nil, fmt.Errorf("%v: expected operator, got %s", pos, lit)
	}
}

func (p *Parser) project() (ProjectNode, error) {
	var cols []string

	for {
		col, err := p.expect(Ident, unexpectedToken)
		if err != nil {
			return ProjectNode{}, err
		}

		cols = append(cols, col)

		if _, more := p.accept(Comma); !more {
			return ProjectNode{Columns: cols}, nil
		}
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

func (p *Parser) sort() (SortNode, error) {
	if _, err := p.expect(By, unexpectedToken); err != nil {
		return SortNode{}, err
	}

	col, err := p.expect(Ident, unexpectedToken)
	if err != nil {
		return SortNode{}, err
	}

	dir, _ := p.accept(Asc, Desc)

	return SortNode{Column: col, Ascending: dir == Asc}, nil
}
