package detect

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/leonweimann/rigitup/internal/config"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		name        string
		files       []string
		wantProfile config.Profile
		wantReasons []string
	}{
		{
			name:        "uv project",
			files:       []string{"pyproject.toml", "uv.lock"},
			wantProfile: config.ProfileUV,
			wantReasons: []string{
				"pyproject.toml found",
				"uv.lock found",
				"package.json not found",
			},
		},
		{
			name:        "mixed project",
			files:       []string{"pyproject.toml", "uv.lock", "package.json"},
			wantProfile: "unknown",
			wantReasons: []string{"mixed Python and Node.js project markers found"},
		},
		{
			name:        "pyproject without uv lock",
			files:       []string{"pyproject.toml"},
			wantProfile: "unknown",
			wantReasons: []string{"pyproject.toml found, but uv.lock not found"},
		},
		{
			name:        "uv lock without pyproject",
			files:       []string{"uv.lock"},
			wantProfile: "unknown",
			wantReasons: []string{"uv.lock found, but pyproject.toml not found"},
		},
		{
			name:        "node project",
			files:       []string{"package.json"},
			wantProfile: "unknown",
			wantReasons: []string{"package.json found"},
		},
		{
			name:        "empty directory",
			wantProfile: "unknown",
			wantReasons: []string{"no supported project markers found"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			directory := t.TempDir()
			for _, filename := range tt.files {
				path := filepath.Join(directory, filename)
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatalf("create %s: %v", filename, err)
				}
			}

			evidence, err := Detect(directory)
			if err != nil {
				t.Fatalf("Detect() error = %v", err)
			}
			if evidence.Profile != tt.wantProfile {
				t.Errorf("Detect() platform = %q, want %q", evidence.Profile, tt.wantProfile)
			}
			if !slices.Equal(evidence.Reasons, tt.wantReasons) {
				t.Errorf("Detect() reasons = %q, want %q", evidence.Reasons, tt.wantReasons)
			}
		})
	}
}

func TestHasFileRejectsDirectory(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "uv.lock"), 0o700); err != nil {
		t.Fatalf("create uv.lock directory: %v", err)
	}

	found, err := HasFile(directory, "uv.lock")
	if err != nil {
		t.Fatalf("hasFile() error = %v", err)
	}
	if found {
		t.Error("hasFile() = true for a directory, want false")
	}
}
