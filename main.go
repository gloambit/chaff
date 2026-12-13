package main

import (
	"os"

	"github.com/gloambit/chaff/pkg/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(2)
	}
}
