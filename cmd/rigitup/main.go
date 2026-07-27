package main

import (
	"os"

	"github.com/leonweimann/rigitup/internal/cmd"
)

var version = "dev" // via -ldflags "-X main.version=..."

func main() {
	code := cmd.Main(version)
	os.Exit(int(code))
}
