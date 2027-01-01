package ql

import (
	"strings"
	"testing"
)

func TestQueries(t *testing.T) {
	cases := []struct {
		input    string
		expected Query
	}{
		{
			"countries",
			Query{Table: "countries"},
		},
		{
			"countries | limit 5",
			Query{Table: "countries", Nodes: []PlanNode{LimitNode{Limit: 5}}},
		},
		{
			"countries | sort by population",
			Query{Table: "countries", Nodes: []PlanNode{SortNode{Column: "population", Ascending: true}}},
		},
		{
			"countries | sort by population asc",
			Query{Table: "countries", Nodes: []PlanNode{SortNode{Column: "population", Ascending: true}}},
		},
		{
			"countries | project name",
			Query{Table: "countries", Nodes: []PlanNode{SortNode{Column: "population", Ascending: false}}},
		},
		{
			"countries | sort by gdp | limit 1",
			Query{Table: "countries", Nodes: []PlanNode{
				SortNode{Column: "gdp"},
				LimitNode{Limit: 1},
			}},
		},
		{
			"countries | project name, capital",
			Query{Table: "countries", Nodes: []PlanNode{
				SortNode{Column: "gdp"},
				LimitNode{Limit: 1},
			}},
		},
	}

	for _, test := range cases {
		parser := NewParser(strings.NewReader(test.input))
		actual, err := parser.Parse()

		if err != nil {
			t.Fatalf("error during parsing: %v", err)
		}

		assertQuery(t, test.input, actual, test.expected)
	}
}

func assertQuery(t *testing.T, input string, actual, expected Query) {
	t.Helper()

	if actual.Table != expected.Table {
		t.Fatalf("expected queried table to be %s, got %s", expected.Table, actual.Table)
	}

	for i, node := range expected.Nodes {
		if node != expected.Nodes[i] {
			t.Errorf("%s: expected %v, got %v", input, node, actual.Nodes[i])
		}
	}
}
