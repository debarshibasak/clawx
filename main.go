package main

import (
	"fmt"
	"os"

	"github.com/adaptive-scale/clawx/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
