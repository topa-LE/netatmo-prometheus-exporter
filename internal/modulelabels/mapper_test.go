package modulelabels

import (
	"reflect"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Sensor Wind":    "sensor_wind",
		" SENSOR--Wind ": "sensor_wind",
		"Sensor___Wind":  "sensor_wind",
		"Sensor / Wind":  "sensor_wind",
		"Sensor 123":     "sensor_123",
		"sensor_wind":    "sensor_wind",
		"Basismodul WZ":  "basismodul_wz",
		"Outdoor.Sensor": "outdoor_sensor",
		"---":            "",
		"":               "",
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			if actual := Normalize(input); actual != expected {
				t.Fatalf(
					"Normalize(%q) = %q; want %q",
					input, actual, expected,
				)
			}
		})
	}
}

func TestOriginalCompatibility(t *testing.T) {
	for _, mode := range []Mode{"", ModeOriginal} {
		mapper, err := New(mode, nil)
		if err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{
			"Sensor Wind",
			"Outdoor Module",
			"Basismodul WZ",
			"sensor_wind",
		} {
			actual, err := mapper.Resolve(name)
			if err != nil || actual != name {
				t.Fatalf(
					"original label changed: %q, %v",
					actual, err,
				)
			}
		}
	}
}

func TestExplicitMappingPrecedence(t *testing.T) {
	for _, mode := range []Mode{ModeOriginal, ModeSnakeCase} {
		mapper, err := New(mode, map[string]string{
			"Outdoor Module": "weather_outdoor",
		})
		if err != nil {
			t.Fatal(err)
		}

		actual, err := mapper.Resolve("Outdoor Module")

		if err != nil || actual != "weather_outdoor" {
			t.Fatalf("mapping precedence failed: %q, %v", actual, err)
		}
	}
}

func TestSnakeCaseFallback(t *testing.T) {
	mapper, err := New(ModeSnakeCase, nil)
	if err != nil {
		t.Fatal(err)
	}

	actual, err := mapper.Resolve("Sensor Wind")

	if err != nil || actual != "sensor_wind" {
		t.Fatalf("normalization failed: %q, %v", actual, err)
	}

	if _, err := mapper.Resolve("---"); err == nil {
		t.Fatal("expected empty normalization error")
	}
}

func TestSevenModuleCompatibility(t *testing.T) {
	expected := map[string]string{
		"Base Module":       "base_station",
		"Outdoor Module":    "sensor_outdoor",
		"Rain Gauge":        "sensor_rain",
		"Office Module":     "sensor_office",
		"Guest Room Module": "sensor_guest",
		"Bedroom Module":    "sensor_bedroom",
		"Sensor Wind":       "sensor_wind",
	}

	mapper, err := New(ModeSnakeCase, expected)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}

	actual, err := mapper.ResolveAll(names)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("module mapping mismatch: %v", actual)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	cases := []struct {
		name    string
		mode    Mode
		mapping map[string]string
	}{
		{
			"invalid mode",
			Mode("unknown"),
			nil,
		},
		{
			"empty source",
			ModeOriginal,
			map[string]string{"": "sensor_wind"},
		},
		{
			"invalid target",
			ModeOriginal,
			map[string]string{"Wind": "Sensor Wind"},
		},
		{
			"duplicate target",
			ModeOriginal,
			map[string]string{
				"Wind A": "sensor_wind",
				"Wind B": "sensor_wind",
			},
		},
		{
			"empty target",
			ModeOriginal,
			map[string]string{"Wind": ""},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.mode, tc.mapping); err == nil {
				t.Fatal("expected configuration error")
			}
		})
	}
}

func TestAutomaticCollision(t *testing.T) {
	mapper, err := New(ModeSnakeCase, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = mapper.ResolveAll([]string{
		"Sensor Wind",
		"sensor-wind",
	})

	if err == nil {
		t.Fatal("expected normalization collision")
	}
}

func TestExplicitFallbackCollision(t *testing.T) {
	mapper, err := New(ModeSnakeCase, map[string]string{
		"Wind Module": "sensor_wind",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = mapper.ResolveAll([]string{
		"Wind Module",
		"Sensor Wind",
	})

	if err == nil {
		t.Fatal("expected explicit/fallback collision")
	}
}

func TestMappingIsImmutable(t *testing.T) {
	mapping := map[string]string{
		"Wind": "sensor_wind",
	}

	mapper, err := New(ModeOriginal, mapping)
	if err != nil {
		t.Fatal(err)
	}

	mapping["Wind"] = "changed"

	actual, err := mapper.Resolve("Wind")

	if err != nil || actual != "sensor_wind" {
		t.Fatal("mapper changed after construction")
	}
}

func TestDecodeMapping(t *testing.T) {
	mapping, err := DecodeMapping(strings.NewReader(
		`{"Sensor Wind":"sensor_wind"}`,
	))
	if err != nil {
		t.Fatal(err)
	}

	if mapping["Sensor Wind"] != "sensor_wind" {
		t.Fatal("decoded mapping mismatch")
	}
}

func TestDecodeInvalidMapping(t *testing.T) {
	cases := []string{
		`null`,
		`[]`,
		`{"Wind":123}`,
		`{"Wind":null}`,
		`{"Wind":"Sensor Wind"}`,
		`{"Wind":"sensor_wind","Wind":"sensor_other"}`,
		`{"Wind":"sensor_wind"} {}`,
		`{"Wind":"sensor_wind"} trailing`,
		`{"Wind":`,
		`{"A":"sensor_wind","B":"sensor_wind"}`,
		strings.Repeat(" ", maxMappingBytes+1),
	}

	for index, input := range cases {
		if _, err := DecodeMapping(strings.NewReader(input)); err == nil {
			t.Fatalf("invalid JSON mapping accepted: case %d", index)
		}
	}
}
