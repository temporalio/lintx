package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/temporalio/lintx/dircycles"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: dircycles")
		fmt.Fprintln(flag.CommandLine.Output(), "Check the current Go module for cycles between sibling directories.")
	}
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}

	findings, err := dircycles.Check(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "dircycles:", err)
		os.Exit(2)
	}
	for _, finding := range findings {
		fmt.Printf("%s -> %s is part of a directory cycle (%s imports %s)\n",
			finding.From, finding.To, finding.Importer, finding.Imported)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}
