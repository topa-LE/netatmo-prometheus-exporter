package collector

import (
	"testing"
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

func TestSensorFreshness(t *testing.T) {
	const now int64 = 100000

	cases := []struct {
		name      string
		timestamp *int64
		rain      *float32
		stale     float64
		weather   bool
	}{
		{"dry", int64Ptr(now - 600), float32Ptr(0), 0, true},
		{"rain", int64Ptr(now - 600), float32Ptr(2.5), 0, true},
		{"boundary", int64Ptr(now - 3600), float32Ptr(0), 0, true},
		{"stale", int64Ptr(now - 3601), float32Ptr(0), 1, false},
		{"missing_timestamp", nil, float32Ptr(0), 1, false},
		{"invalid_timestamp", int64Ptr(0), float32Ptr(0), 1, false},
		{"future_timestamp", int64Ptr(now + 600), float32Ptr(0), 1, false},
		{"missing_rain", int64Ptr(now - 600), nil, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := &netatmo.DeviceCollection{}
			data.Body.Devices = []*netatmo.Device{
				{
					ID:          "station-1",
					ModuleName:  "Station",
					HomeName:    "Home",
					StationName: "Station",
					LinkedModules: []*netatmo.Device{
						{
							ID:             "rain-1",
							ModuleName:     "Rain",
							Type:           "NAModule3",
							BatteryPercent: int32Ptr(100),
							RFStatus:       int32Ptr(85),
							DashboardData: netatmo.DashboardData{
								LastMeasure: tc.timestamp,
								Rain:        tc.rain,
								Rain1Hour:   tc.rain,
								Rain1Day:    tc.rain,
							},
						},
					},
				},
			}

			c := New(logrus.New(),
				func() (*netatmo.DeviceCollection, error) {
					return data, nil
				}, time.Hour, time.Hour)

			c.clock = func() time.Time {
				return time.Unix(now, 0)
			}
			c.RefreshData(c.clock())

			reg := prometheus.NewPedanticRegistry()
			reg.MustRegister(c)
			families, err := reg.Gather()
			if err != nil {
				t.Fatal(err)
			}

			values := make(map[string]float64)
			for _, family := range families {
				for _, metric := range family.Metric {
					for _, label := range metric.Label {
						if label.GetName() == "module" &&
							label.GetValue() == "Rain" {
							values[family.GetName()] =
								metric.GetGauge().GetValue()
						}
					}
				}
			}

			check := func(name string, want float64) {
				t.Helper()
				got, exists := values[name]
				if !exists || got != want {
					t.Fatalf("%s: got %v present=%v, want %v",
						name, got, exists, want)
				}
			}

			check("netatmo_sensor_battery_percent", 100)
			check("netatmo_sensor_rf_signal_strength", 85)
			check("netatmo_sensor_stale", tc.stale)

			if tc.timestamp != nil && *tc.timestamp > 0 {
				check("netatmo_sensor_updated", float64(*tc.timestamp))
			} else if _, exists := values["netatmo_sensor_updated"]; exists {
				t.Fatal("invalid timestamp exported")
			}

			for _, name := range []string{
				"netatmo_sensor_rain_amount_mm",
				"netatmo_sensor_rain_amount_last_hour_mm",
				"netatmo_sensor_rain_amount_today_mm",
			} {
				if tc.weather {
					check(name, float64(*tc.rain))
				} else if _, exists := values[name]; exists {
					t.Fatalf("unexpected weather metric: %s", name)
				}
			}
		})
	}
}
