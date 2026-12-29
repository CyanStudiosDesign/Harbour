package projectconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const FileName = ".harbour/config.yaml"

type Config struct {
	Version int            `yaml:"version" json:"version"`
	Project Project        `yaml:"project" json:"project"`
	API     API            `yaml:"api" json:"api"`
	Auth    map[string]any `yaml:"auth,omitempty" json:"auth,omitempty"`
	Storage map[string]any `yaml:"storage,omitempty" json:"storage,omitempty"`
}

type Project struct {
	Name      string `yaml:"name,omitempty" json:"name,omitempty"`
	PublicURL string `yaml:"public_url,omitempty" json:"public_url,omitempty"`
}

type API struct {
	REST        EndpointConfig      `yaml:"rest" json:"rest"`
	GraphQL     GraphQLConfig       `yaml:"graphql" json:"graphql"`
	Collections map[string]Exposure `yaml:"collections,omitempty" json:"collections,omitempty"`
}

type EndpointConfig struct {
	Enabled bool `yaml:"enabled" json:"enabled"`
}

type GraphQLConfig struct {
	Enabled bool   `yaml:"enabled" json:"enabled"`
	Path    string `yaml:"path,omitempty" json:"path,omitempty"`
}

type Exposure struct {
	REST    bool     `yaml:"rest" json:"rest"`
	GraphQL bool     `yaml:"graphql" json:"graphql"`
	Fields  []string `yaml:"fields,omitempty" json:"fields,omitempty"`
}

func Default() Config {
	return Config{Version: 1, API: API{
		REST:        EndpointConfig{Enabled: true},
		GraphQL:     GraphQLConfig{Enabled: false, Path: "/graphql"},
		Collections: map[string]Exposure{},
	}}
}

func Path(projectDir string) string { return filepath.Join(projectDir, FileName) }

func Load(projectDir string) (Config, error) {
	cfg := Default()
	raw, err := os.ReadFile(Path(projectDir))
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("invalid project config: %w", err)
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.API.GraphQL.Path == "" {
		cfg.API.GraphQL.Path = "/graphql"
	}
	if !strings.HasPrefix(cfg.API.GraphQL.Path, "/") {
		return cfg, fmt.Errorf("graphql path must start with /")
	}
	if cfg.API.Collections == nil {
		cfg.API.Collections = map[string]Exposure{}
	}
	return cfg, nil
}

func Save(projectDir string, cfg Config) error {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.API.GraphQL.Path == "" {
		cfg.API.GraphQL.Path = "/graphql"
	}
	if !strings.HasPrefix(cfg.API.GraphQL.Path, "/") {
		return fmt.Errorf("graphql path must start with /")
	}
	if cfg.API.Collections == nil {
		cfg.API.Collections = map[string]Exposure{}
	}
	raw, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	dir := filepath.Dir(Path(projectDir))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "config-*.yaml")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, Path(projectDir))
}

func (c Config) ExposesREST(collection string) bool {
	if !c.API.REST.Enabled {
		return false
	}
	if e, ok := c.API.Collections[collection]; ok {
		return e.REST
	}
	return true
}

func (c Config) ExposesGraphQL(collection string) bool {
	if !c.API.GraphQL.Enabled {
		return false
	}
	if e, ok := c.API.Collections[collection]; ok {
		return e.GraphQL
	}
	return false
}

func (c Config) GraphQLFields(collection string) []string {
	if e, ok := c.API.Collections[collection]; ok {
		return e.Fields
	}
	return nil
}
