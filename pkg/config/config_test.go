package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

type testConf struct {
	Host    string        `yaml:"host" env:"TEST_HOST"`
	Port    int           `yaml:"port" env:"TEST_PORT"`
	Secret  string        `yaml:"-" env:"TEST_SECRET"`
	Origins []string      `yaml:"origins" env:"TEST_ORIGINS"`
	TTL     time.Duration `yaml:"ttl" env:"TEST_TTL"`
	Nested  struct {
		On bool `yaml:"on" env:"TEST_ON"`
	} `yaml:"nested"`
}

func TestLoadAppliesEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	yaml := "host: localhost\nport: 1\nsecret: from-yaml\norigins: [a]\nttl: 1h\nnested:\n  on: false\n"
	if err := os.WriteFile(filepath.Join(dir, "test.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_PORT", "8080")
	t.Setenv("TEST_SECRET", "s3cret")
	t.Setenv("TEST_ORIGINS", "http://a, http://b")
	t.Setenv("TEST_TTL", "30m")
	t.Setenv("TEST_ON", "true")

	var c testConf
	(&Configurator{BaseDir: dir}).Load("config/test", &c, nil)

	if c.Host != "localhost" || c.Port != 8080 {
		t.Fatalf("got host=%q port=%d", c.Host, c.Port)
	}
	if c.Secret != "s3cret" {
		t.Fatalf("secret must come from env only, got %q", c.Secret)
	}
	if len(c.Origins) != 2 || c.Origins[1] != "http://b" {
		t.Fatalf("origins = %v", c.Origins)
	}
	if c.TTL != 30*time.Minute || !c.Nested.On {
		t.Fatalf("ttl=%v nested.on=%v", c.TTL, c.Nested.On)
	}
}

func TestSecretIgnoredInYAML(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "s.yaml"), []byte("secret: leaked\nport: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var c testConf
	(&Configurator{BaseDir: dir}).Load("s", &c, nil)
	if c.Secret != "" {
		t.Fatalf("secret was read from YAML: %q", c.Secret)
	}
}
