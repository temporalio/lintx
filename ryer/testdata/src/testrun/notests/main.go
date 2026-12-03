package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(run(context.Background()))
}

func run(ctx context.Context) int { return 0 } // want "no test drives the program through run"
