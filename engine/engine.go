package engine

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/mikael-kolanowski/wax/ql"
)

type ValueKind int

const (
	ValueKindInt ValueKind = iota
	ValueKindFloat
	ValueKindString
)

type Value struct {
	Kind  ValueKind
	Int   int
	Float float64
	Str   string
}

func (v Value) Compare(other Value) int {
	if v.Kind != other.Kind {
		return 0
	}

	switch v.Kind {
	case ValueKindInt:
		return cmp.Compare(v.Int, other.Int)
	case ValueKindFloat:
		return cmp.Compare(v.Float, other.Float)
	case ValueKindString:
		return cmp.Compare(v.Str, other.Str)
	default:
		return 0
	}
}

func (v Value) String() string {
	switch v.Kind {
	case ValueKindInt:
		return fmt.Sprintf("%d", v.Int)
	case ValueKindFloat:
		return fmt.Sprintf("%f", v.Float)
	case ValueKindString:
		return v.Str
	default:
		return ""
	}
}

func Int(value int) Value {
	return Value{Kind: ValueKindInt, Int: value}
}

func Float(value float64) Value {
	return Value{Kind: ValueKindFloat, Float: value}
}

func String(value string) Value {
	return Value{Kind: ValueKindString, Str: value}
}

type Row struct {
	Id     int64
	Values map[string]Value
}

func (r Row) String() string {
	values := make([]string, 0, len(r.Values))
	for k, v := range r.Values {
		values = append(values, fmt.Sprintf("%s: %s", k, v.String()))
	}
	return fmt.Sprintf("Row{Id: %d, Values: {%s}}", r.Id, strings.Join(values, ", "))
}

type Column struct {
	Name string
	Kind ValueKind
}

type Schema []Column

func (s Schema) Names() []string {
	var columnNames []string

	for _, col := range s {
		columnNames = append(columnNames, col.Name)
	}

	return columnNames
}

type Table interface {
	Scan() Operator
	Schema() Schema
}

type InMemoryTable struct {
	Rows    []Row
	Columns Schema
}

// Scan returns an Operator that streams the table's rows in stored order.
func (t *InMemoryTable) Scan() Operator {
	return &Source{rows: t.Rows, schema: t.Schema()}
}

func (t *InMemoryTable) Schema() Schema {
	return t.Columns
}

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

type Engine struct {
	Tables map[string]Table
}

func NewEngine() *Engine {
	return &Engine{
		Tables: make(map[string]Table),
	}
}

func (e *Engine) AddTable(name string, table Table) {
	e.Tables[name] = table
}

func (e *Engine) Execute(input string) (*Result, error) {
	parser := ql.NewParser(strings.NewReader(input))
	query, err := parser.Parse()
	if err != nil {
		return nil, err
	}

	planner := Planner{
		Tables: e.Tables,
	}
	plan, err := planner.Plan(query)
	if err != nil {
		return nil, err
	}

	return Execute(*plan)
}
