package engine

import (
	"fmt"
	"io"
	"slices"

	"github.com/mikael-kolanowski/wax/ql"
)

type Plan struct {
	Root Operator
	//Schama Schema
}

type Planner struct {
	Tables map[string]Table
}

func (p *Planner) Plan(query ql.Query) (*Plan, error) {
	table, ok := p.Tables[query.Table]
	if !ok {
		return nil, fmt.Errorf("no such table: %s", query.Table)
	}

	currentUpstream := table.Scan()
	for _, node := range query.Nodes {
		op, err := p.compileNode(node, currentUpstream)
		if err != nil {
			return nil, err
		}
		currentUpstream = op
	}

	return &Plan{Root: currentUpstream}, nil
}

// TODO: add schema information!
func (p *Planner) compileNode(node ql.PlanNode, upstream Operator) (Operator, error) {
	switch n := node.(type) {
	case ql.ProjectNode:
		return p.compileProject(n, upstream)
	case ql.LimitNode:
		return p.compileLimit(n, upstream)
	case ql.SortNode:
		return p.compileSort(n, upstream)
	default:
		return nil, fmt.Errorf("invalid operator")
	}
}

func noSuchColumn(column string) error {
	return fmt.Errorf("no such column: %s", column)
}

func (p *Planner) compileProject(node ql.ProjectNode, upstream Operator) (Operator, error) {
	upstreamColumns := upstream.Schema().Names()
	for _, col := range node.Columns {
		if !slices.Contains(upstreamColumns, col) {
			return nil, noSuchColumn(col)
		}
	}
	return &Project{upstream: upstream, columns: node.Columns}, nil
}

func (p *Planner) compileLimit(limit ql.LimitNode, upstream Operator) (Operator, error) {
	return &Limit{limit: limit.Limit, upstream: upstream}, nil
}

func (p *Planner) compileSort(sort ql.SortNode, upstream Operator) (Operator, error) {
	if !slices.Contains(upstream.Schema().Names(), sort.Column) {
		return nil, noSuchColumn(sort.Column)
	}
	return &Sort{upstream: upstream, column: sort.Column, ascending: sort.Ascending}, nil
}

type Result struct {
	Rows   []Row
	Schema Schema
}

func Execute(plan Plan) (*Result, error) {
	rows := make([]Row, 0, 16)
	plan.Root.Init()
	for {
		row, err := plan.Root.Next()
		if err == io.EOF {
			return &Result{
				Rows:   rows,
				Schema: plan.Root.Schema(),
			}, nil
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
}
