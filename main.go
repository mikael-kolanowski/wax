package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/mikael-kolanowski/wax/engine"
)

func main() {
	fmt.Println("Hello, database world!")

	// Nordic countries. Population from each national statistics office (early 2026),
	// GDP in millions of current US$ (World Bank, 2025), highest point in metres
	// above sea level.
	table := &engine.InMemoryTable{
		Columns: engine.Schema{
			{Name: "name", Kind: engine.ValueKindString},
			{Name: "capital", Kind: engine.ValueKindString},
			{Name: "currency", Kind: engine.ValueKindString},
			{Name: "population", Kind: engine.ValueKindInt},
			{Name: "area", Kind: engine.ValueKindInt},
			{Name: "gdp", Kind: engine.ValueKindInt},
			{Name: "highest_point", Kind: engine.ValueKindFloat},
		},
		Rows: []engine.Row{
			{Id: 1, Values: map[string]engine.Value{
				"name":          engine.String("Sweden"),
				"capital":       engine.String("Stockholm"),
				"currency":      engine.String("SEK"),
				"population":    engine.Int(10_613_531),
				"area":          engine.Int(450_295),
				"gdp":           engine.Int(668_999),
				"highest_point": engine.Float(2_096.8), // Kebnekaise, north peak
			}},
			{Id: 2, Values: map[string]engine.Value{
				"name":          engine.String("Norway"),
				"capital":       engine.String("Oslo"),
				"currency":      engine.String("NOK"),
				"population":    engine.Int(5_627_400),
				"area":          engine.Int(385_207),
				"gdp":           engine.Int(530_756),
				"highest_point": engine.Float(2_469), // Galdhøpiggen
			}},
			{Id: 3, Values: map[string]engine.Value{
				"name":          engine.String("Denmark"),
				"capital":       engine.String("Copenhagen"),
				"currency":      engine.String("DKK"),
				"population":    engine.Int(6_025_603),
				"area":          engine.Int(43_094),
				"gdp":           engine.Int(462_527),
				"highest_point": engine.Float(170.86), // Møllehøj
			}},
			{Id: 4, Values: map[string]engine.Value{
				"name":          engine.String("Finland"),
				"capital":       engine.String("Helsinki"),
				"currency":      engine.String("EUR"),
				"population":    engine.Int(5_652_881),
				"area":          engine.Int(338_424),
				"gdp":           engine.Int(317_039),
				"highest_point": engine.Float(1_324), // Halti
			}},
			{Id: 5, Values: map[string]engine.Value{
				"name":          engine.String("Iceland"),
				"capital":       engine.String("Reykjavík"),
				"currency":      engine.String("ISK"),
				"population":    engine.Int(394_324),
				"area":          engine.Int(103_000),
				"gdp":           engine.Int(38_583),
				"highest_point": engine.Float(2_110), // Hvannadalshnúkur
			}},
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	engine := engine.NewEngine()
	engine.AddTable("countries", table)
	for scanner.Scan() {
		line := scanner.Text()
		res, err := engine.Execute(line)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		for _, row := range res.Rows {
			fmt.Printf("%v\n", row)
		}
		fmt.Println()
	}
}
