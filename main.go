package main

import (
	"os"

	"github.com/hurstg02/adventOfCode2026/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
