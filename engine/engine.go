package engine

import (
	"cmp"
	"fmt"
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
