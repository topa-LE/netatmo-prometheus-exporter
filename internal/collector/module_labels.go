package collector

import (
	"fmt"

	netatmo "github.com/exzz/netatmo-api-go"
)

// resolveModuleLabel preserves the existing ID fallback.
func (c *NetatmoCollector) resolveModuleLabel(device *netatmo.Device) (string, error) {
	name := device.ModuleName

	if name == "" {
		name = "id-" + device.ID
	}

	if c.ModuleLabels == nil {
		return name, nil
	}

	return c.ModuleLabels.Resolve(name)
}

// validateModuleLabels checks the complete device collection before
// replacing the cache. Distinct homes and stations remain independent.
func (c *NetatmoCollector) validateModuleLabels(devices *netatmo.DeviceCollection) error {
	if devices == nil {
		return fmt.Errorf("missing device collection")
	}

	type identity struct {
		home    string
		station string
		module  string
	}

	seen := make(map[identity]string)

	check := func(device *netatmo.Device, station, home string) error {
		if device == nil {
			return fmt.Errorf("missing module device")
		}

		label, err := c.resolveModuleLabel(device)
		if err != nil {
			return err
		}

		key := identity{
			home:    home,
			station: station,
			module:  label,
		}

		if _, exists := seen[key]; exists {
			return fmt.Errorf(
				"duplicate module label %q in station %q, home %q",
				label, station, home,
			)
		}

		seen[key] = device.ID
		return nil
	}

	for _, device := range devices.Devices() {
		if device == nil {
			return fmt.Errorf("missing station device")
		}

		station := device.StationName //nolint: staticcheck
		home := device.HomeName

		if err := check(device, station, home); err != nil {
			return err
		}

		for _, module := range device.LinkedModules {
			if err := check(module, station, home); err != nil {
				return err
			}
		}
	}

	return nil
}
