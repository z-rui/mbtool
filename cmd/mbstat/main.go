package main

import (
	"flag"
	"log"
	"os"

	"github.com/z-rui/mbtool"
)

func mustOpen(filename string) *os.File {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	return f
}

func main() {
	flag.Parse()

	codeTable := mbtool.NewCodeTable()
	opts := mbtool.ParseOptions{
		CodeSep: "\t",
	}
	for _, filename := range flag.Args() {
		f := mustOpen(filename)
		err := mbtool.ParseToCodeTable(codeTable, f, opts)
		if err != nil {
			log.Fatal(err)
		}
		f.Close()
	}
	lookup := NewLookupTable(codeTable)
	analyzer := NewAnalyzer(os.Stdout, lookup)
	analyzer.Analyze(os.Stdin)
}
