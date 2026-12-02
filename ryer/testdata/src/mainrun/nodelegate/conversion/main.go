// Command conversion keeps some of the program in main.
package main

import (
	"os"

	"example.com/tool"
)

func main() { // want `define run`
	_ = tool.RunTool(os.Args)
	_ = []string(os.Args)
}
