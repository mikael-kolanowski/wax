package engine

import (
	"io"
	"slices"
)

// Operator is a pull-based stream of rows. Each call to Next returns the next
// row; once the stream is exhausted, Next returns io.EOF.
type Operator interface {
	Init() error
	Next() (Row, error)
	Schema() Schema
}

type Source struct {
	cursor int
	rows   []Row
	schema Schema
}

func (s *Source) Init() error {
	s.cursor = 0
	return nil
}

func (s *Source) Next() (Row, error) {
	if s.cursor == len(s.rows) {
		return Row{}, io.EOF
	}
	row := s.rows[s.cursor]
	s.cursor++
	return row, nil
}

func (s *Source) Schema() Schema {
	return s.schema
}

type Project struct {
	upstream Operator
	columns  []string
}

func (p *Project) Init() error {
	return p.upstream.Init()
}

func (p *Project) Next() (Row, error) {
	raw, err := p.upstream.Next()
	if err != nil {
		return Row{}, err
	}
	values := make(map[string]Value, len(p.columns))
	for _, column := range p.columns {
		values[column] = raw.Values[column]
	}
	return Row{Id: raw.Id, Values: values}, nil
}

func (p *Project) Schema() Schema {
	var schema Schema
	for _, col := range p.upstream.Schema() {
		if slices.Contains(p.columns, col.Name) {
			schema = append(schema, col)
		}
	}
	return schema
}

type Filter struct {
	upstream  Operator
	predicate func(Row) bool
}

func (f *Filter) Init() error {
	return f.upstream.Init()
}

func (f *Filter) Next() (Row, error) {
	for {
		row, err := f.upstream.Next()
		if err != nil {
			return Row{}, err
		}
		if f.predicate(row) {
			return row, nil
		}
	}
}

func (f *Filter) Schema() Schema {
	return f.upstream.Schema()
}

type Limit struct {
	upstream Operator
	limit    int

	// state
	fetched int
}

func (l *Limit) Init() error {
	l.fetched = 0
	return l.upstream.Init()
}

func (l *Limit) Next() (Row, error) {
	if l.fetched >= l.limit {
		return Row{}, io.EOF
	}

	row, err := l.upstream.Next()
	if err != nil {
		return Row{}, err
	}
	l.fetched++
	return row, nil
}

func (l *Limit) Schema() Schema {
	return l.upstream.Schema()
}

type Sort struct {
	upstream  Operator
	column    string
	ascending bool

	// state
	rows   []Row
	cursor int
}

func (s *Sort) Init() error {
	if err := s.upstream.Init(); err != nil {
		return err
	}

	rows, err := drain(s.upstream)
	if err != nil {
		return err
	}
	var direction int
	if s.ascending {
		direction = 1
	} else {
		direction = -1
	}
	slices.SortFunc(rows, func(a Row, b Row) int {
		aValue := a.Values[s.column]
		bValue := b.Values[s.column]

		return direction * aValue.Compare(bValue)
	})
	s.rows = rows
	s.cursor = 0
	return nil
}

func (s *Sort) Next() (Row, error) {
	if s.cursor == len(s.rows) {
		return Row{}, io.EOF
	}
	row := s.rows[s.cursor]
	s.cursor++
	return row, nil
}

func (s *Sort) Schema() Schema {
	return s.upstream.Schema()
}

func drain(source Operator) ([]Row, error) {
	rows := make([]Row, 0, 16)

	for {
		row, err := source.Next()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
}
