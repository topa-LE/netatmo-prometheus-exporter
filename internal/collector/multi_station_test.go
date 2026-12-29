package collector

import (
	"fmt"
	"strings"
	"testing"
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"

	"github.com/topa-LE/netatmo-prometheus-exporter/internal/modulelabels"
)

func multiStationFixture(
	id, home, station string,
	timestamp int64,
	extraIndoor bool,
	rain float32,
	wind int32,
) *netatmo.Device {

	base := &netatmo.Device{
		ID:          id,
		ModuleName:  "Base Module",
		HomeName:    home,
		StationName: station,
		Type:        "NAMain",
		WifiStatus:  int32Ptr(50),
		DashboardData: netatmo.DashboardData{
			LastMeasure: int64Ptr(timestamp),
			Temperature: float32Ptr(22),
			Humidity:    int32Ptr(50),
			CO2:         int32Ptr(700),
			Noise:       int32Ptr(35),
			Pressure:    float32Ptr(1015),
		},
	}

	base.LinkedModules = []*netatmo.Device{
		{
			ID:             id + "-outdoor",
			ModuleName:     "Outdoor Sensor",
			Type:           "NAModule1",
			BatteryPercent: int32Ptr(90),
			RFStatus:       int32Ptr(70),
			DashboardData: netatmo.DashboardData{
				LastMeasure: int64Ptr(timestamp),
				Temperature: float32Ptr(7),
				Humidity:    int32Ptr(80),
			},
		},
		{
			ID:             id + "-rain",
			ModuleName:     "Sensor Rain",
			Type:           "NAModule3",
			BatteryPercent: int32Ptr(100),
			RFStatus:       int32Ptr(75),
			DashboardData: netatmo.DashboardData{
				LastMeasure: int64Ptr(timestamp),
				Rain:        float32Ptr(rain),
				Rain1Hour:   float32Ptr(rain),
				Rain1Day:    float32Ptr(rain),
			},
		},
		{
			ID:             id + "-wind",
			ModuleName:     "Sensor Wind",
			Type:           "NAModule2",
			BatteryPercent: int32Ptr(100),
			RFStatus:       int32Ptr(70),
			DashboardData: netatmo.DashboardData{
				LastMeasure:  int64Ptr(timestamp),
				WindStrength: int32Ptr(wind),
				WindAngle:    int32Ptr(270),
				GustStrength: int32Ptr(wind + 4),
				GustAngle:    int32Ptr(280),
			},
		},
	}

	if extraIndoor {
		for i := 1; i <= 3; i++ {
			base.LinkedModules = append(
				base.LinkedModules,
				&netatmo.Device{
					ID:             fmt.Sprintf("%s-indoor-%d", id, i),
					ModuleName:     fmt.Sprintf("Indoor %d", i),
					Type:           "NAModule4",
					BatteryPercent: int32Ptr(80),
					RFStatus:       int32Ptr(72),
					DashboardData: netatmo.DashboardData{
						LastMeasure: int64Ptr(timestamp),
						Temperature: float32Ptr(21),
						Humidity:    int32Ptr(45),
						CO2:         int32Ptr(600),
					},
				},
			)
		}
	}

	return base
}

func TestMultiStationMetrics(t *testing.T) {
	const now int64 = 100000

	for _, mapped := range []bool{false, true} {
		for _, separateHomes := range []bool{false, true} {
			name := fmt.Sprintf(
				"mapped_%t_separate_homes_%t",
				mapped, separateHomes,
			)

			t.Run(name, func(t *testing.T) {
				home1, home2 := "Home", "Home"
				station1, station2 := "House", "Cabin"

				if separateHomes {
					home2 = "Second Home"
					station2 = station1
				}

				first := multiStationFixture(
					"station-1", home1, station1,
					now-600, true, 0, 7,
				)

				second := multiStationFixture(
					"station-2", home2, station2,
					now-600, false, 2.5, 12,
				)

				data := &netatmo.DeviceCollection{}
				data.Body.Devices = []*netatmo.Device{
					first, second,
				}

				c := New(
					logrus.New(),
					func() (*netatmo.DeviceCollection, error) {
						return data, nil
					},
					time.Hour,
					time.Hour,
				)

				c.clock = func() time.Time {
					return time.Unix(now, 0)
				}

				rainName := "Sensor Rain"
				windName := "Sensor Wind"

				if mapped {
					mapper, err := modulelabels.New(
						modulelabels.ModeSnakeCase,
						map[string]string{
							"Sensor Rain": "rain_gauge",
						},
					)
					if err != nil {
						t.Fatal(err)
					}

					c.ModuleLabels = mapper
					rainName = "rain_gauge"
					windName = "sensor_wind"
				}

				registry := prometheus.NewPedanticRegistry()
				registry.MustRegister(c)

				type identity struct {
					home, station, module, metric string
				}

				gather := func() map[identity]float64 {
					t.Helper()

					c.RefreshData(c.clock())

					families, err := registry.Gather()
					if err != nil {
						t.Fatal(err)
					}

					values := make(map[identity]float64)

					for _, family := range families {
						if !strings.HasPrefix(
							family.GetName(),
							"netatmo_sensor_",
						) {
							continue
						}

						for _, metric := range family.Metric {
							labels := map[string]string{}

							for _, label := range metric.Label {
								labels[label.GetName()] =
									label.GetValue()
							}

							key := identity{
								labels["home"],
								labels["station"],
								labels["module"],
								family.GetName(),
							}

							if key.home == "" ||
								key.station == "" ||
								key.module == "" {
								t.Fatalf("Missing identity: %+v", key)
							}

							if _, exists := values[key]; exists {
								t.Fatalf("Duplicate identity: %+v", key)
							}

							values[key] = metric.GetGauge().GetValue()
						}
					}

					return values
				}

				check := func(
					values map[identity]float64,
					home, station, module, metric string,
					want float64,
				) {
					t.Helper()

					key := identity{
						home, station, module,
						"netatmo_sensor_" + metric,
					}

					got, exists := values[key]

					if !exists || got != want {
						t.Fatalf(
							"%+v: got=%v present=%v want=%v",
							key, got, exists, want,
						)
					}
				}

				values := gather()

				if len(values) != 90 {
					t.Fatalf(
						"Expected 90 sensor series, got %d",
						len(values),
					)
				}

				modules := map[[3]string]bool{}
				legacy := 0

				for key := range values {
					modules[[3]string{
						key.home, key.station, key.module,
					}] = true

					if key.metric != "netatmo_sensor_stale" && key.metric != "netatmo_sensor_present" {
						legacy++
					}
				}

				if len(modules) != 11 || legacy != 68 {
					t.Fatalf(
						"Expected 11 modules and 68 legacy series, got %d and %d",
						len(modules), legacy,
					)
				}

				check(values, home1, station1,
					rainName, "rain_amount_mm", 0)

				check(values, home2, station2,
					rainName, "rain_amount_mm", 2.5)

				check(values, home1, station1,
					windName, "wind_strength_kph", 7)

				check(values, home2, station2,
					windName, "wind_strength_kph", 12)

				// Make only the second rain sensor stale.
				second.LinkedModules[1].DashboardData.LastMeasure =
					int64Ptr(now - 3601)

				values = gather()

				if len(values) != 87 {
					t.Fatalf(
						"Expected 87 series with one stale rain sensor, got %d",
						len(values),
					)
				}

				check(values, home1, station1,
					rainName, "stale", 0)

				check(values, home1, station1,
					rainName, "rain_amount_mm", 0)

				check(values, home2, station2,
					rainName, "stale", 1)

				check(values, home2, station2,
					rainName, "battery_percent", 100)

				check(values, home2, station2,
					rainName, "rf_signal_strength", 75)

				check(values, home2, station2,
					rainName, "updated", float64(now-3601))

				for _, suffix := range []string{
					"rain_amount_mm",
					"rain_amount_last_hour_mm",
					"rain_amount_today_mm",
				} {
					key := identity{
						home2, station2, rainName,
						"netatmo_sensor_" + suffix,
					}

					if _, exists := values[key]; exists {
						t.Fatalf(
							"Stale weather metric exported: %+v",
							key,
						)
					}
				}

				// Restore a current, valid dry measurement.
				rain := &second.LinkedModules[1].DashboardData
				rain.LastMeasure = int64Ptr(now - 60)
				rain.Rain = float32Ptr(0)
				rain.Rain1Hour = float32Ptr(0)
				rain.Rain1Day = float32Ptr(0)

				values = gather()

				if len(values) != 90 {
					t.Fatalf(
						"Expected 90 recovered series, got %d",
						len(values),
					)
				}

				check(values, home2, station2,
					rainName, "stale", 0)

				check(values, home2, station2,
					rainName, "rain_amount_mm", 0)

				check(values, home2, station2,
					rainName, "updated", float64(now-60))

				t.Log("11 modules, 68 legacy series, 90 total series")
				t.Log("Independent station freshness and recovery verified")
			})
		}
	}
}
