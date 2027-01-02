package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/mikael-kolanowski/wax/engine"
	"github.com/olekukonko/tablewriter"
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

	banner()

	engine := engine.NewEngine()
	engine.AddTable("countries", table)

	rl, err := readline.New("wax> ")
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	for {
		line, err := rl.Readline()
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)

		if line == ".tables" {
			listTables(engine)
			continue
		} else if strings.HasPrefix(line, ".schema") {
			describeTable(engine, line)
		} else {
			result, err := engine.Execute(line)
			if err != nil {
				fmt.Println(err.Error())
				continue
			}
			mkTable(*result).Render()
		}
	}
}

func listTables(engine *engine.Engine) {
	for table, _ := range engine.Tables {
		fmt.Println(table)
	}
}

func describeTable(e *engine.Engine, line string) {
	tableName := strings.TrimSpace(strings.TrimPrefix(line, ".schema"))
	if table, ok := e.Tables[tableName]; ok {
		t := tablewriter.NewTable(os.Stdout)
		t.Header([]string{"Column", "Type"})
		for _, col := range table.Schema() {
			var typ string
			switch col.Kind {
			case engine.ValueKindInt:
				typ = "int"
			case engine.ValueKindFloat:
				typ = "float"
			case engine.ValueKindString:
				typ = "string"
			}
			t.Append([]string{col.Name, typ})
		}
		t.Render()
	} else {
		fmt.Println("no such table: ", tableName)
	}
}

func mkTable(result engine.Result) *tablewriter.Table {
	table := tablewriter.NewTable(os.Stdout)

	table.Header(result.Schema.Names())
	for _, row := range result.Rows {
		var values []string
		for _, col := range result.Schema.Names() {
			values = append(values, row.Values[col].String())
		}
		table.Append(values)
	}
	return table
}

func banner() {
	fmt.Println("( )  _  ( )             ")
	fmt.Println("| | ( ) | |   _ _       ")
	fmt.Println("| | | | | | /'_` )(`\\/')")
	fmt.Println("| (_/ \\_) |( (_| | >  < ")
	fmt.Println("`\\___x___/'`\\__,_)(_/\\_)")
}
