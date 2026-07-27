package cmd

import (
	"fmt"
	"os"

	"github.com/leonweimann/rigitup/internal/cmd/deps"
	"github.com/leonweimann/rigitup/internal/cmd/root"
)

type exitCode int

const (
	exitOk     exitCode = 0
	exitError  exitCode = 1
	exitCancel exitCode = 2
)

func Main(version string) exitCode {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return exitError
	}

	dependencies := &deps.Dependencies{
		Dir:    wd,
		Out:    os.Stdout,
		ErrOut: os.Stderr,
		In:     os.Stdin,
	}

	rootCmd := root.New(dependencies, root.Options{Version: version})

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(dependencies.ErrOut, "error: %v\n", err)
		return exitError
	}

	return exitOk
}
