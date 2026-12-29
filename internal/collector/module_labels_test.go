package collector

import (
	"testing"
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
	"github.com/topa-LE/netatmo-prometheus-exporter/internal/modulelabels"
)

func moduleLabelFixture() *netatmo.DeviceCollection {
	data := &netatmo.DeviceCollection{}

	data.Body.Devices = []*netatmo.Device{
		{
			ID:          "base-1",
			ModuleName:  "Base Module",
			HomeName:    "Home",
			StationName: "Station",
			DashboardData: netatmo.DashboardData{
				LastMeasure: int64Ptr(3500),
				Temperature: float32Ptr(21),
			},
			LinkedModules: []*netatmo.Device{
				{
					ID:             "wind-1",
					ModuleName:     "Sensor Wind",
					BatteryPercent: int32Ptr(100),
					RFStatus:       int32Ptr(74),
					DashboardData: netatmo.DashboardData{
						LastMeasure:  int64Ptr(3500),
						WindStrength: int32Ptr(7),
						WindAngle:    int32Ptr(284),
						GustStrength: int32Ptr(13),
						GustAngle:    int32Ptr(303),
					},
				},
			},
		},
	}

	return data
}

func TestNativeModuleLabelMetrics(t *testing.T) {
	cases := []struct {
		name    string
		mode    modulelabels.Mode
		mapping map[string]string
		base    string
		wind    string
	}{
		{
			name: "original",
			mode: modulelabels.ModeOriginal,
			base: "Base Module",
			wind: "Sensor Wind",
		},
		{
			name: "snake_case",
			mode: modulelabels.ModeSnakeCase,
			base: "base_module",
			wind: "sensor_wind",
		},
		{
			name: "custom",
			mode: modulelabels.ModeSnakeCase,
			mapping: map[string]string{
				"Base Module": "base_station",
			},
			base: "base_station",
			wind: "sensor_wind",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := moduleLabelFixture()

			mapper, err := modulelabels.New(tc.mode, tc.mapping)
			if err != nil {
				t.Fatal(err)
			}

			c := New(
				logrus.New(),
				func() (*netatmo.DeviceCollection, error) {
					return data, nil
				},
				time.Hour,
				time.Hour,
			)

			c.ModuleLabels = mapper
			c.clock = func() time.Time {
				return time.Unix(3600, 0)
			}

			c.RefreshData(c.clock())

			if c.lastRefreshError != nil {
				t.Fatal(c.lastRefreshError)
			}

			registry := prometheus.NewRegistry()
			registry.MustRegister(c)

			families, err := registry.Gather()
			if err != nil {
				t.Fatal(err)
			}

			expected := map[string]float64{
				"netatmo_sensor_wind_strength_kph":           7,
				"netatmo_sensor_wind_direction_degrees":      284,
				"netatmo_sensor_wind_gust_strength_kph":      13,
				"netatmo_sensor_wind_gust_direction_degrees": 303,
				"netatmo_sensor_battery_percent":             100,
				"netatmo_sensor_rf_signal_strength":          74,
				"netatmo_sensor_present":                     1,
				"netatmo_sensor_stale":                       0,
				"netatmo_sensor_updated":                     3500,
			}

			found := make(map[string]bool)
			count := 0

			for _, family := range families {
				for _, metric := range family.Metric {
					labels := make(map[string]string)

					for _, label := range metric.Label {
						labels[label.GetName()] = label.GetValue()
					}

					module := labels["module"]
					if module == "" {
						continue
					}

					if labels["home"] != "Home" ||
						labels["station"] != "Station" {
						t.Fatal("home or station label changed")
					}

					switch module {
					case tc.base:
						if family.GetName() ==
							"netatmo_sensor_temperature_celsius" &&
							metric.GetGauge().GetValue() != 21 {
							t.Fatal("base temperature changed")
						}
					case tc.wind:
						value, exists := expected[family.GetName()]
						if !exists ||
							metric.GetGauge().GetValue() != value {
							t.Fatalf("wind metric changed: %s",
								family.GetName())
						}
						found[family.GetName()] = true
						count++
					default:
						t.Fatalf("unexpected module label: %q", module)
					}
				}
			}

			if count != 9 || len(found) != 9 {
				t.Fatalf("expected nine wind series, got %d", count)
			}
		})
	}
}

func TestModuleLabelCollisionPreservesCache(t *testing.T) {
	data := moduleLabelFixture()

	mapper, err := modulelabels.New(
		modulelabels.ModeSnakeCase, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	c := New(
		logrus.New(),
		func() (*netatmo.DeviceCollection, error) {
			return data, nil
		},
		time.Hour,
		time.Hour,
	)

	c.ModuleLabels = mapper
	now := time.Unix(3600, 0)
	c.RefreshData(now)

	if c.lastRefreshError != nil {
		t.Fatal(c.lastRefreshError)
	}

	original := c.cachedData
	originalTime := c.cacheTimestamp

	data = moduleLabelFixture()
	data.Body.Devices[0].LinkedModules = append(
		data.Body.Devices[0].LinkedModules,
		&netatmo.Device{
			ID:         "wind-2",
			ModuleName: "sensor-wind",
		},
	)

	c.RefreshData(now.Add(time.Minute))

	if c.lastRefreshError == nil {
		t.Fatal("expected collision error")
	}

	if c.cachedData != original ||
		c.cacheTimestamp != originalTime {
		t.Fatal("invalid data replaced the valid cache")
	}
}

func TestModuleLabelStationScope(t *testing.T) {
	data := moduleLabelFixture()

	second := moduleLabelFixture().Body.Devices[0]
	second.StationName = "Second Station"

	data.Body.Devices = append(data.Body.Devices, second)

	mapper, err := modulelabels.New(
		modulelabels.ModeSnakeCase, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	c := &NetatmoCollector{ModuleLabels: mapper}

	if err := c.validateModuleLabels(data); err != nil {
		t.Fatalf("independent stations rejected: %v", err)
	}
}

func TestModuleLabelIDFallback(t *testing.T) {
	device := &netatmo.Device{ID: "aa:bb:cc"}

	c := &NetatmoCollector{}

	actual, err := c.resolveModuleLabel(device)
	if err != nil || actual != "id-aa:bb:cc" {
		t.Fatal("original ID fallback changed")
	}

	mapper, err := modulelabels.New(
		modulelabels.ModeSnakeCase, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	c.ModuleLabels = mapper

	actual, err = c.resolveModuleLabel(device)
	if err != nil || actual != "id_aa_bb_cc" {
		t.Fatal("normalized ID fallback incorrect")
	}
}
