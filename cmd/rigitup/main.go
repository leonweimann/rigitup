package main

import (
	"fmt"
	"os"

	"github.com/leonweimann/rigitup/internal/cli"
)

var version = "dev" // via -ldflags "-X main.version=..."

func main() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	app := &cli.App{Dir: wd, Out: os.Stdout, Err: os.Stderr, In: os.Stdin, Version: version}
	if err := cli.New(app).Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
