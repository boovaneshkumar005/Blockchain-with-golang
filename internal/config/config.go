package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the node configuration
type Config struct {
	Consensus        string `yaml:"consensus"`         // "pow" or "pos"
	InitialDifficulty int   `yaml:"initialDifficulty"`
	MiningReward      int64  `yaml:"miningReward"`
	NodeAddress      string `yaml:"nodeAddress"`
	P2PPort          string `yaml:"p2pPort"`
	APIPort          string `yaml:"apiPort"`
	MinerAddress     string `yaml:"minerAddress"`
	TargetBlockTime  string `yaml:"targetBlockTime"` // e.g., "10m"
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults
	if config.P2PPort == "" {
		config.P2PPort = "3001"
	}
	if config.APIPort == "" {
		config.APIPort = "3000"
	}
	if config.InitialDifficulty == 0 {
		config.InitialDifficulty = 2
	}
	if config.MiningReward == 0 {
		config.MiningReward = 50
	}
	if config.TargetBlockTime == "" {
		config.TargetBlockTime = "10m"
	}

	return &config, nil
}

// GetTargetBlockTimeDuration returns the target block time as a duration
func (c *Config) GetTargetBlockTimeDuration() (time.Duration, error) {
	return time.ParseDuration(c.TargetBlockTime)
}

