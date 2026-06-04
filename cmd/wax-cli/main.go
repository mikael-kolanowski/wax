package main

import (
	"flag"
	"os"
)

func main() {
	flag.Parse()
	if flag.NArg() == 0 {
		os.Stderr.WriteString("no command specified\n")
		os.Exit(1)
	}
}
