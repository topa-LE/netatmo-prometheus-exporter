package collector

import (
	"errors"
	"testing"
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

func TestSensorPresenceLifecycle(t *testing.T) {
	const start int64 = 100000

	now := time.Unix(start, 0)
	missing := false
	apiFailure := false

	read := func() (*netatmo.DeviceCollection, error) {
		if apiFailure {
			return nil, errors.New("simulated API failure")
		}

		first := multiStationFixture(
			"station-1", "Home", "House",
			now.Unix()-60, true, 0, 7,
		)

		second := multiStationFixture(
			"station-2", "Home", "Cabin",
			now.Unix()-60, false, 0, 12,
		)

		if missing {
			second.LinkedModules = append(
				second.LinkedModules[:1],
				second.LinkedModules[2:]...,
			)
		}

		data := &netatmo.DeviceCollection{}
		data.Body.Devices = []*netatmo.Device{first, second}

		return data, nil
	}

	c := New(logrus.New(), read, time.Hour, time.Hour)
	c.clock = func() time.Time { return now }

	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(c)

	type identity struct {
		station string
		module  string
		metric  string
	}

	gather := func() map[identity]float64 {
		t.Helper()

		c.RefreshData(now)

		families, err := registry.Gather()
		if err != nil {
			t.Fatal(err)
		}

		values := make(map[identity]float64)

		for _, family := range families {
			for _, metric := range family.Metric {
				key := identity{metric: family.GetName()}

				for _, label := range metric.Label {
					switch label.GetName() {
					case "station":
						key.station = label.GetValue()
					case "module":
						key.module = label.GetValue()
					}
				}

				values[key] = metric.GetGauge().GetValue()
			}
		}

		return values
	}

	check := func(
		values map[identity]float64,
		key identity,
		want float64,
	) {
		t.Helper()

		got, exists := values[key]
		if !exists || got != want {
			t.Fatalf(
				"%+v: got=%v present=%v want=%v",
				key, got, exists, want,
			)
		}
	}

	absent := func(values map[identity]float64, key identity) {
		t.Helper()

		if _, exists := values[key]; exists {
			t.Fatalf("Unexpected metric: %+v", key)
		}
	}

	house := identity{
		"House", "Sensor Rain", "netatmo_sensor_present",
	}

	cabin := identity{
		"Cabin", "Sensor Rain", "netatmo_sensor_present",
	}

	rain := identity{
		"Cabin", "Sensor Rain", "netatmo_sensor_rain_amount_mm",
	}

	battery := identity{
		"Cabin", "Sensor Rain", "netatmo_sensor_battery_percent",
	}

	up := identity{"", "", "netatmo_up"}

	// Both stations initially report their rain sensors.
	values := gather()
	check(values, house, 1)
	check(values, cabin, 1)
	check(values, rain, 0)
	check(values, up, 1)
	t.Log("PASS: initial two-station inventory")

	// A failed API request must not mark sensors as missing.
	now = now.Add(time.Minute)
	apiFailure = true

	values = gather()
	check(values, house, 1)
	check(values, cabin, 1)
	check(values, up, 0)
	t.Log("PASS: API failure preserves last successful presence")

	// A successful snapshot omits only the cabin rain sensor.
	now = now.Add(time.Minute)
	apiFailure = false
	missing = true

	values = gather()
	check(values, house, 1)
	check(values, cabin, 0)
	check(values, up, 1)
	absent(values, rain)
	absent(values, battery)
	t.Log("PASS: missing sensor isolated without fabricated data")

	// A subsequent API error must preserve the missing state.
	now = now.Add(time.Minute)
	apiFailure = true

	values = gather()
	check(values, cabin, 0)
	check(values, house, 1)
	check(values, up, 0)
	t.Log("PASS: missing state survives API failure")

	// Sensor recovery must preserve its original labels.
	now = now.Add(time.Minute)
	apiFailure = false
	missing = false

	values = gather()
	check(values, cabin, 1)
	check(values, rain, 0)
	check(values, battery, 100)
	check(values, up, 1)
	t.Log("PASS: sensor recovery with valid zero measurement")

	// Retain the missing identity until exactly 24 hours.
	lastSeen := now
	missing = true
	now = now.Add(time.Minute)

	values = gather()
	check(values, cabin, 0)

	now = lastSeen.Add(24*time.Hour - time.Second)
	values = gather()
	check(values, cabin, 0)
	check(values, house, 1)
	t.Log("PASS: missing identity retained before 24-hour boundary")

	now = lastSeen.Add(24 * time.Hour)
	values = gather()
	absent(values, cabin)
	check(values, house, 1)

	c.cacheLock.RLock()
	inventorySize := len(c.sensorInventory)
	c.cacheLock.RUnlock()

	if inventorySize != 10 {
		t.Fatalf("Expected 10 retained identities, got %d", inventorySize)
	}
	t.Log("PASS: expired identity removed from inventory")

	// An expired sensor can be discovered again.
	now = now.Add(time.Minute)
	missing = false

	values = gather()
	check(values, cabin, 1)
	check(values, rain, 0)
	check(values, up, 1)
	t.Log("PASS: rediscovery after inventory expiry")
}

func TestPresenceRejectsNilSnapshot(t *testing.T) {
	now := time.Unix(100000, 0)

	c := New(
		logrus.New(),
		func() (*netatmo.DeviceCollection, error) {
			return nil, nil
		},
		time.Hour,
		time.Hour,
	)

	c.clock = func() time.Time { return now }
	c.RefreshData(now)

	if c.lastRefreshError == nil {
		t.Fatal("Nil API snapshot must be rejected")
	}

	if c.cachedData != nil || len(c.sensorInventory) != 0 {
		t.Fatal("Invalid snapshot changed the cache or inventory")
	}
}
