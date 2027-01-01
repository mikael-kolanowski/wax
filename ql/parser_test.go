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
	}

	for _, test := range cases {
		parser := NewParser(strings.NewReader(test.input))
		actual, err := parser.Parse()

		if err != nil {
			t.Fatalf("error during parsing: %v", err)
		}

		assertQuery(t, actual, test.expected)
	}
}

func assertQuery(t *testing.T, actual, expected Query) {
	t.Helper()

	if actual.Table != expected.Table {
		t.Fatalf("expected queried table to be %s, got %s", expected.Table, actual.Table)
	}

	for i, node := range expected.Nodes {
		if node != expected.Nodes[i] {
			t.Errorf("position %d: expected %v, got %v", i, node, actual.Nodes[i])
		}
	}
}
