package config

import (
	"fmt"
	"os"

	"github.com/topa-LE/netatmo-prometheus-exporter/internal/modulelabels"
)

// LoadModuleLabels validates the optional mapping before runtime startup.
// A nil mapper preserves the original collector behavior.
func (cfg Config) LoadModuleLabels() (*modulelabels.Mapper, error) {
	if cfg.ModuleLabelMapFile == "" &&
		(cfg.ModuleLabelMode == "" ||
			cfg.ModuleLabelMode == string(modulelabels.ModeOriginal)) {
		return nil, nil
	}

	var mapping map[string]string

	if cfg.ModuleLabelMapFile != "" {
		file, err := os.Open(cfg.ModuleLabelMapFile)
		if err != nil {
			return nil, fmt.Errorf("open module mapping: %w", err)
		}
		defer file.Close()

		mapping, err = modulelabels.DecodeMapping(file)
		if err != nil {
			return nil, fmt.Errorf("decode module mapping: %w", err)
		}
	}

	return modulelabels.New(
		modulelabels.Mode(cfg.ModuleLabelMode),
		mapping,
	)
}
