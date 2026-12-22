package main

import (
	"os"

	"github.com/whaaaley/countersign/src/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
