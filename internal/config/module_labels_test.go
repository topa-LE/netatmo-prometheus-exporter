package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModuleLabelConfiguration(t *testing.T) {
	mapper, err := (Config{}).LoadModuleLabels()
	if err != nil || mapper != nil {
		t.Fatal("default configuration must preserve original behavior")
	}

	path := filepath.Join(t.TempDir(), "modules.json")

	if err := os.WriteFile(path, []byte(
		`{"Outdoor Module":"weather_outdoor"}`,
	), 0600); err != nil {
		t.Fatal(err)
	}

	env := map[string]string{
		"NETATMO_MODULE_LABEL_MODE":     "snake_case",
		"NETATMO_MODULE_LABEL_MAP_FILE": path,
	}

	cfg, err := ParseStartup(
		[]string{"test", "--token-file", "token.json"},
		func(key string) string { return env[key] },
	)
	if err != nil {
		t.Fatal(err)
	}

	mapper, err = cfg.LoadModuleLabels()
	if err != nil {
		t.Fatal(err)
	}

	for source, expected := range map[string]string{
		"Outdoor Module": "weather_outdoor",
		"Sensor Wind":    "sensor_wind",
	} {
		actual, err := mapper.Resolve(source)
		if err != nil || actual != expected {
			t.Fatalf("unexpected mapping: %q, %v", actual, err)
		}
	}
}

func TestModuleLabelCLI(t *testing.T) {
	cfg, err := ParseStartup(
		[]string{
			"test",
			"--token-file", "token.json",
			"--module-label-mode", "snake_case",
		},
		func(string) string { return "" },
	)
	if err != nil {
		t.Fatal(err)
	}

	mapper, err := cfg.LoadModuleLabels()
	if err != nil {
		t.Fatal(err)
	}

	actual, err := mapper.Resolve("Sensor Wind")
	if err != nil || actual != "sensor_wind" {
		t.Fatalf("CLI mapping failed: %q, %v", actual, err)
	}
}

func TestInvalidModuleLabelConfiguration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.json")

	if err := os.WriteFile(path, []byte(
		`{"Wind":"Invalid Label"}`,
	), 0600); err != nil {
		t.Fatal(err)
	}

	cases := []Config{
		{ModuleLabelMode: "unsupported"},
		{ModuleLabelMapFile: path},
		{ModuleLabelMapFile: path + ".missing"},
	}

	for _, cfg := range cases {
		if _, err := cfg.LoadModuleLabels(); err == nil {
			t.Fatal("invalid configuration accepted")
		}
	}
}
