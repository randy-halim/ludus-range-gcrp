package common

import (
	"os"

	"gopkg.in/yaml.v3"
)

// ProcessConfig holds top-level configuration for any process.
type ProcessConfig struct {
	Name        string             `yaml:"name"`
	ModbusPort  int                `yaml:"modbus_port"`
	HTTPPort    int                `yaml:"http_port"`
	Simulation  map[string]float64 `yaml:"simulation"`
	Discovery   map[string]string  `yaml:"discovery,omitempty"`    // For Overseer to find others
	UpstreamURL string             `yaml:"upstream_url,omitempty"` // For simulations to find upstream
}

// LoadConfig reads a YAML config from the given path.
func LoadConfig(path string) (*ProcessConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg ProcessConfig
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
