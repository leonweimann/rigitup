package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const exampleConfig = `apiVersion: rigitup.dev/v1alpha1
kind: Installation

repository: leonweimann/example-api
defaultBranch: main
profile: uv

release:
  enabled: true
  trigger: local
  signTags: false

images:
  enabled: true
  policy: release
  cosign: true

apps:
- name: api
  port: 8000
  healthPath: /health
  productionUrl: https://api.example.com

deployment:
  enabled: false
  provider: dokploy
  baseUrl: https://deploy.example.com
  composeId: abc123

labels:
  exclusive: false
`

func TestParse(t *testing.T) {
	want := Config{
		APIVersion:    APIVersion,
		Kind:          Kind,
		Repository:    "leonweimann/example-api",
		DefaultBranch: "main",
		Profile:       ProfileUV,
		Release: Release{
			Enabled:  true,
			Trigger:  ReleaseTriggerLocal,
			SignTags: false,
		},
		Images: Images{
			Enabled: true,
			Policy:  ImagePolicyRelease,
			Cosign:  true,
		},
		Apps: []App{
			{
				Name:          "api",
				Port:          8000,
				HealthPath:    "/health",
				ProductionURL: "https://api.example.com",
			},
		},
		Deployment: Deployment{
			Enabled:   false,
			Provider:  DeploymentProviderDokploy,
			BaseURL:   "https://deploy.example.com",
			ComposeID: "abc123",
		},
		Labels: Labels{
			Exclusive: false,
		},
	}

	got, err := Parse(strings.NewReader(exampleConfig))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() = %#v, want %#v", got, want)
	}
}

func TestLoad(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, Filename)
	if err := os.WriteFile(path, []byte(exampleConfig), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	got, err := Load(directory)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Repository != "leonweimann/example-api" {
		t.Errorf("Load() repository = %q, want %q", got.Repository, "leonweimann/example-api")
	}
}

func TestParseRejectsInvalidDocuments(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		wantErr string
	}{
		{
			name:    "empty",
			config:  "",
			wantErr: "config is empty",
		},
		{
			name: "unknown field",
			config: `apiVersion: rigitup.dev/v1alpha1
kind: Installation
unknown: true
`,
			wantErr: "field unknown not found in type config.Config",
		},
		{
			name: "unsupported api version",
			config: `apiVersion: rigitup.dev/v2
kind: Installation
`,
			wantErr: `unsupported apiVersion "rigitup.dev/v2"`,
		},
		{
			name: "unsupported kind",
			config: `apiVersion: rigitup.dev/v1alpha1
kind: Project
`,
			wantErr: `unsupported kind "Project"`,
		},
		{
			name: "multiple documents",
			config: `apiVersion: rigitup.dev/v1alpha1
kind: Installation
---
apiVersion: rigitup.dev/v1alpha1
kind: Installation
`,
			wantErr: "exactly one YAML document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tt.config))
			if err == nil {
				t.Fatal("Parse() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse() error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
