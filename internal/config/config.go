package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

const (
	Filename   = "rigitup.yaml"
	APIVersion = "rigitup.dev/v1alpha1"
	Kind       = "Installation"
)

type Profile string

const (
	ProfileUV    Profile = "uv"
	ProfileNext  Profile = "next"
	ProfileTurbo Profile = "turbo"
)

type ReleaseTrigger string

const (
	ReleaseTriggerLocal     ReleaseTrigger = "local"
	ReleaseTriggerGitHubApp ReleaseTrigger = "github-app"
)

type ImagePolicy string

const (
	ImagePolicyRelease ImagePolicy = "release"
	ImagePolicyPush    ImagePolicy = "push"
)

type DeploymentProvider string

const (
	DeploymentProviderDokploy DeploymentProvider = "dokploy"
)

type Config struct {
	APIVersion    string     `yaml:"apiVersion"`
	Kind          string     `yaml:"kind"`
	Repository    string     `yaml:"repository"`
	DefaultBranch string     `yaml:"defaultBranch"`
	Profile       Profile    `yaml:"profile"`
	Release       Release    `yaml:"release"`
	Images        Images     `yaml:"images"`
	Apps          []App      `yaml:"apps"`
	Deployment    Deployment `yaml:"deployment"`
	Labels        Labels     `yaml:"labels"`
}

type Release struct {
	Enabled  bool           `yaml:"enabled"`
	Trigger  ReleaseTrigger `yaml:"trigger"`
	SignTags bool           `yaml:"signTags"`
}

type Images struct {
	Enabled bool        `yaml:"enabled"`
	Policy  ImagePolicy `yaml:"policy"`
	Cosign  bool        `yaml:"cosign"`
}

type App struct {
	Name          string `yaml:"name"`
	Port          int    `yaml:"port"`
	HealthPath    string `yaml:"healthPath"`
	ProductionURL string `yaml:"productionUrl"`
}

type Deployment struct {
	Enabled   bool               `yaml:"enabled"`
	Provider  DeploymentProvider `yaml:"provider"`
	BaseURL   string             `yaml:"baseUrl"`
	ComposeID string             `yaml:"composeId"`
}

type Labels struct {
	Exclusive bool `yaml:"exclusive"`
}

// Load reads rigitup.yaml from directory.
func Load(directory string) (Config, error) {
	path := filepath.Join(directory, Filename)

	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config %q: %w", path, err)
	}
	defer file.Close()

	cfg, err := Parse(file)
	if err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	return cfg, nil
}

// Parse decodes one rigitup configuration document.
func Parse(reader io.Reader) (Config, error) {
	decoder := yaml.NewDecoder(reader)
	decoder.KnownFields(true)

	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		if errors.Is(err, io.EOF) {
			return Config{}, errors.New("config is empty")
		}
		return Config{}, fmt.Errorf("decode YAML: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, fmt.Errorf("decode YAML: %w", err)
		}
		return Config{}, errors.New("config must contain exactly one YAML document")
	}

	if cfg.APIVersion != APIVersion {
		return Config{}, fmt.Errorf("unsupported apiVersion %q, want %q", cfg.APIVersion, APIVersion)
	}
	if cfg.Kind != Kind {
		return Config{}, fmt.Errorf("unsupported kind %q, want %q", cfg.Kind, Kind)
	}

	return cfg, nil
}
