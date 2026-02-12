package configloader

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type stubSecretProvider struct{ val map[string]string }

func (s stubSecretProvider) GetSecret(ctx context.Context, key string) (string, error) {
	if v, ok := s.val[key]; ok {
		return v, nil
	}
	return "", nil
}

type sampleConfig struct {
	Name     string `yaml:"name"`
	Password string `yaml:"password"`
	Color    string `yaml:"color"`
}

func TestLoadsAndResolvesSecrets(t *testing.T) {
	yamlCfg := []byte(`
name: widget
password: ${SECRET:DB_PASSWORD}
`)

	loader := Loader{Secrets: stubSecretProvider{val: map[string]string{"DB_PASSWORD": "s3cr3t"}}}
	var cfg sampleConfig
	if err := loader.Load(context.Background(), yamlCfg, &cfg); err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if cfg.Password != "s3cr3t" {
		t.Fatalf("expected secret substituted, got %s", cfg.Password)
	}
	if cfg.Name != "widget" {
		t.Fatalf("expected name widget, got %s", cfg.Name)
	}
}

func TestEnvWithDefault(t *testing.T) {
	yamlCfg := []byte(`
name: widget
color: ${ENV:COLOR|green}
`)

	loader := Loader{}
	var cfg sampleConfig
	if err := loader.Load(context.Background(), yamlCfg, &cfg); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if cfg.Color != "green" {
		t.Fatalf("expected color green, got %s", cfg.Color)
	}
	if cfg.Name != "widget" {
		t.Fatalf("expected name widget, got %s", cfg.Name)
	}
}

func TestEnvSet(t *testing.T) {
	t.Setenv("COLOR", "red")
	yamlCfg := []byte(`
color: ${ENV:COLOR|green}
`)

	loader := Loader{}
	var cfg sampleConfig
	if err := loader.Load(context.Background(), yamlCfg, &cfg); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if cfg.Color != "red" {
		t.Fatalf("expected color red, got %s", cfg.Color)
	}
}

func TestFileSubstitution(t *testing.T) {
	dir := t.TempDir()
	secretPath := filepath.Join(dir, "mysecret.txt")
	if err := os.WriteFile(secretPath, []byte("file-secret"), 0o600); err != nil {
		t.Fatalf("write secret: %v", err)
	}

	// Load directly via Load to test relative path resolution with no base dir (checks CWD usually, but here we might need abs path or ensure CWD behavior)
	// But `resolveNode` uses `filepath.Join(baseDir, rel)`. If baseDir is empty, it uses `rel`.
	// So we need to provide absolute path or ensure CWD is correct.
	// Let's use absolute path for this test case in Load.
	
	// Better yet, use LoadFiles which provides the baseDir.
	
	mainFile := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(mainFile, []byte("password: ${FILE:mysecret.txt}\n"), 0o600); err != nil {
		t.Fatalf("write main: %v", err)
	}

	loader := Loader{}
	var cfg sampleConfig
	if err := loader.LoadFiles(context.Background(), []string{mainFile}, &cfg); err != nil {
		t.Fatalf("load files failed: %v", err)
	}
	
	if cfg.Password != "file-secret" {
		t.Fatalf("expected file-secret, got %s", cfg.Password)
	}
}

func TestDeepMerge(t *testing.T) {
	dir := t.TempDir()
	
	file1 := filepath.Join(dir, "base.yaml")
	file2 := filepath.Join(dir, "override.yaml")
	
	// Base: nested structure
	// Override: change one field in nested, leave other
	
os.WriteFile(file1, []byte(`
database:
  host: localhost
  port: 5432
  options:
    ssl: true
`), 0o600)

	os.WriteFile(file2, []byte(`
database:
  host: remote
  options:
    retries: 3
`), 0o600)

	type DBConfig struct {
		Host    string `yaml:"host"`
		Port    int    `yaml:"port"`
		Options struct {
			SSL     bool `yaml:"ssl"`
			Retries int  `yaml:"retries"`
		} `yaml:"options"`
	}
type Config struct {
		Database DBConfig `yaml:"database"`
	}

	loader := Loader{}
	var cfg Config
	if err := loader.LoadFiles(context.Background(), []string{file1, file2}, &cfg); err != nil {
		t.Fatalf("load files failed: %v", err)
	}

	if cfg.Database.Host != "remote" {
		t.Errorf("expected host remote, got %s", cfg.Database.Host)
	}
	if cfg.Database.Port != 5432 {
		t.Errorf("expected port 5432, got %d", cfg.Database.Port)
	}
	if !cfg.Database.Options.SSL {
		t.Errorf("expected ssl true")
	}
	if cfg.Database.Options.Retries != 3 {
		t.Errorf("expected retries 3, got %d", cfg.Database.Options.Retries)
	}
}

func TestDeepMergeListReplacement(t *testing.T) {
	// Arrays/Lists are typically replaced, not merged, in standard YAML merge logic.
	// Let's verify this behavior.
	dir := t.TempDir()
	file1 := filepath.Join(dir, "base.yaml")
	file2 := filepath.Join(dir, "override.yaml")

	os.WriteFile(file1, []byte(`
items:
  - one
  - two
`), 0o600)
	os.WriteFile(file2, []byte(`
items:
  - three
`), 0o600)

	var cfg struct {
		Items []string `yaml:"items"`
	}
	loader := Loader{}
	if err := loader.LoadFiles(context.Background(), []string{file1, file2}, &cfg); err != nil {
		t.Fatalf("load failed: %v", err)
	}
	
	if len(cfg.Items) != 1 || cfg.Items[0] != "three" {
		t.Fatalf("expected list replacement [three], got %v", cfg.Items)
	}
}