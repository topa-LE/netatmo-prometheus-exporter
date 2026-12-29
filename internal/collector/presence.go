package collector

import (
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
)

const sensorInventoryRetention = 24 * time.Hour

var presentDesc = prometheus.NewDesc(
	sensorPrefix+"present",
	"One if the sensor is present in the last successful API snapshot, zero if previously known but missing.",
	varLabels,
	nil,
)

type sensorIdentity struct {
	module  string
	station string
	home    string
}

type sensorPresence struct {
	lastSeen time.Time
	present  bool
}

// updatePresence must be called with cacheLock held.
// Only successful, validated API snapshots update the inventory.
func (c *NetatmoCollector) updatePresence(
	devices *netatmo.DeviceCollection,
	now time.Time,
) {
	if c.sensorInventory == nil {
		c.sensorInventory = make(map[sensorIdentity]sensorPresence)
	}

	for key, entry := range c.sensorInventory {
		if now.Sub(entry.lastSeen) >= sensorInventoryRetention {
			delete(c.sensorInventory, key)
			continue
		}

		entry.present = false
		c.sensorInventory[key] = entry
	}

	remember := func(device *netatmo.Device, station, home string) {
		label, err := c.resolveModuleLabel(device)
		if err != nil {
			return
		}

		key := sensorIdentity{
			module:  label,
			station: station,
			home:    home,
		}

		c.sensorInventory[key] = sensorPresence{
			lastSeen: now,
			present:  true,
		}
	}

	for _, device := range devices.Devices() {
		station := device.StationName
		home := device.HomeName

		remember(device, station, home)

		for _, module := range device.LinkedModules {
			remember(module, station, home)
		}
	}
}

// collectPresence must be called with cacheLock held.
// API failures do not change the last successful presence state.
// Consumers must check netatmo_up before interpreting presence.
func (c *NetatmoCollector) collectPresence(
	ch chan<- prometheus.Metric,
	now time.Time,
) {
	for key, entry := range c.sensorInventory {
		if now.Sub(entry.lastSeen) >= sensorInventoryRetention {
			continue
		}

		value := 0.0
		if entry.present {
			value = 1
		}

		c.sendMetric(
			ch, presentDesc, prometheus.GaugeValue,
			value, key.module, key.station, key.home,
		)
	}
}
