// Package config loads YAML configuration files and lets environment variables override them.
//
// Rules:
//   - YAML files in config/ hold non-secret defaults only.
//   - Any field tagged `env:"NAME"` is overridden by that environment variable when it is set.
//   - Secret fields are tagged `yaml:"-"` so they can only ever come from the environment.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Configurator loads config files from a base directory.
type Configurator struct {
	BaseDir string
}

// DefaultConfigurator reads from COLLINA_CONFIG_DIR, or ./config when unset.
var DefaultConfigurator = &Configurator{BaseDir: envOr("COLLINA_CONFIG_DIR", "config")}

// Load reads <BaseDir>/<name>.yaml into target, applies env overrides, then runs validate (optional).
// name may be given with or without the "config/" prefix used by the reference project.
func (c *Configurator) Load(name string, target interface{}, validate func(config interface{})) {
	name = strings.TrimPrefix(name, "config/")
	path := filepath.Join(c.BaseDir, name+".yaml")

	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("config: cannot read %s: %v", path, err))
	}
	if err := yaml.Unmarshal(data, target); err != nil {
		panic(fmt.Sprintf("config: cannot parse %s: %v", path, err))
	}
	if err := ApplyEnv(target); err != nil {
		panic(fmt.Sprintf("config: %s: %v", path, err))
	}
	if validate != nil {
		validate(target)
	}
}

// ApplyEnv walks a struct (recursively) and sets every field tagged `env:"NAME"` from the environment.
func ApplyEnv(target interface{}) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("ApplyEnv expects a pointer to a struct")
	}
	return applyEnv(v.Elem())
}

func applyEnv(v reflect.Value) error {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)
		if !field.IsExported() {
			continue
		}
		if fv.Kind() == reflect.Struct && field.Type != reflect.TypeOf(time.Duration(0)) {
			if err := applyEnv(fv); err != nil {
				return err
			}
			continue
		}
		name := field.Tag.Get("env")
		if name == "" {
			continue
		}
		raw, ok := os.LookupEnv(name)
		if !ok {
			continue
		}
		if err := setValue(fv, raw); err != nil {
			return fmt.Errorf("env %s: %w", name, err)
		}
	}
	return nil
}

func setValue(fv reflect.Value, raw string) error {
	if fv.Type() == reflect.TypeOf(time.Duration(0)) {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return err
		}
		fv.SetInt(int64(d))
		return nil
	}
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		fv.SetInt(n)
	case reflect.Slice:
		if fv.Type().Elem().Kind() != reflect.String {
			return fmt.Errorf("unsupported slice type %s", fv.Type())
		}
		parts := []string{}
		for _, p := range strings.Split(raw, ",") {
			if p = strings.TrimSpace(p); p != "" {
				parts = append(parts, p)
			}
		}
		fv.Set(reflect.ValueOf(parts))
	default:
		return fmt.Errorf("unsupported field type %s", fv.Type())
	}
	return nil
}

// LoadDotEnv reads KEY=VALUE lines from a .env file into the process environment.
// Variables that are already set are never overwritten. A missing file is not an error.
func LoadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
