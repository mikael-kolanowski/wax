package engine

import (
	"slices"
	"testing"
)

func TestProjectSchema(t *testing.T) {
	engine := NewEngine()
	engine.AddTable("countries", countries())

	actual, err := engine.Execute("countries | project name, capital")
	if err != nil {
		t.Fatalf("failed with error: %v", err.Error())
	}

	if !slices.Equal(actual.Schema, Schema([]Column{
		{Name: "name", Kind: ValueKindString},
		{Name: "capital", Kind: ValueKindString},
	})) {
		t.Errorf("nope")
	}
}

func countries() *InMemoryTable {
	return &InMemoryTable{
		Columns: Schema{
			{Name: "name", Kind: ValueKindString},
			{Name: "capital", Kind: ValueKindString},
			{Name: "currency", Kind: ValueKindString},
			{Name: "population", Kind: ValueKindInt},
			{Name: "area", Kind: ValueKindInt},
			{Name: "gdp", Kind: ValueKindInt},
			{Name: "highest_point", Kind: ValueKindFloat},
		},
		Rows: []Row{
			{Id: 1, Values: map[string]Value{
				"name":          String("Sweden"),
				"capital":       String("Stockholm"),
				"currency":      String("SEK"),
				"population":    Int(10_613_531),
				"area":          Int(450_295),
				"gdp":           Int(668_999),
				"highest_point": Float(2_096.8), // Kebnekaise, north peak
			}},
			{Id: 2, Values: map[string]Value{
				"name":          String("Norway"),
				"capital":       String("Oslo"),
				"currency":      String("NOK"),
				"population":    Int(5_627_400),
				"area":          Int(385_207),
				"gdp":           Int(530_756),
				"highest_point": Float(2_469), // Galdhøpiggen
			}},
			{Id: 3, Values: map[string]Value{
				"name":          String("Denmark"),
				"capital":       String("Copenhagen"),
				"currency":      String("DKK"),
				"population":    Int(6_025_603),
				"area":          Int(43_094),
				"gdp":           Int(462_527),
				"highest_point": Float(170.86), // Møllehøj
			}},
			{Id: 4, Values: map[string]Value{
				"name":          String("Finland"),
				"capital":       String("Helsinki"),
				"currency":      String("EUR"),
				"population":    Int(5_652_881),
				"area":          Int(338_424),
				"gdp":           Int(317_039),
				"highest_point": Float(1_324), // Halti
			}},
			{Id: 5, Values: map[string]Value{
				"name":          String("Iceland"),
				"capital":       String("Reykjavík"),
				"currency":      String("ISK"),
				"population":    Int(394_324),
				"area":          Int(103_000),
				"gdp":           Int(38_583),
				"highest_point": Float(2_110), // Hvannadalshnúkur
			}},
		},
	}
}
