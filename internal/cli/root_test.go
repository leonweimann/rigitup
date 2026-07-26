package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootShowsCommandsAndVersion(t *testing.T) {
	var out bytes.Buffer
	app := &App{Out: &out, Err: &out, Version: "0.0.0-dev"}
	cmd := New(app)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}

	for _, want := range []string{"rigitup", "GitHub-Repository"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("help output misses %q:\n%s", want, out.String())
		}
	}
}
