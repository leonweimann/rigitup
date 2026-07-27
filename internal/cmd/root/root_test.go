package root

import (
	"bytes"
	"strings"
	"testing"

	"github.com/leonweimann/rigitup/internal/cmd/deps"
)

func TestRootShowsCommands(t *testing.T) {
	var out bytes.Buffer
	dependencies := &deps.Dependencies{
		In:     strings.NewReader(""),
		Out:    &out,
		ErrOut: &out,
	}
	cmd := New(dependencies, Options{Version: "0.0.0-dev"})
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}

	for _, want := range []string{"rigitup", "GitHub-Repository", "init"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("help output misses %q:\n%s", want, out.String())
		}
	}
}

func TestRootShowsVersion(t *testing.T) {
	var out bytes.Buffer
	dependencies := &deps.Dependencies{
		In:     strings.NewReader(""),
		Out:    &out,
		ErrOut: &out,
	}
	cmd := New(dependencies, Options{Version: "0.0.0-dev"})
	cmd.SetArgs([]string{"--version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}

	if want := "0.0.0-dev"; !strings.Contains(out.String(), want) {
		t.Errorf("version output misses %q:\n%s", want, out.String())
	}
}
