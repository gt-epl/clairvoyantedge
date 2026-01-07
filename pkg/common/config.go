package common

import (
	"os"

	"gopkg.in/yaml.v3"
)

type CloudConfig struct {
	Address                    string `yaml:"address"`
	SegmentSourceSelectionMode string `yaml:"segmentSourceSelectionMode"` // how are nodes connected to retrieve segments. see enums in cloud/metadata.go
	BookKeepingMode            string `yaml:"bookKeepingMode"`            // how are segment sources tracked and managed. see enums in cloud/metadata.go
	RedisAddress               string `yaml:"redisAddress"`
	NodeInfoFile               string `yaml:"nodeInfoFile"`     // same as ClientRunnerConfig.NodeInfoFile
	NodeLocationFile           string `yaml:"nodeLocationFile"` // same as ClientRunnerConfig.NodeLocationFile
	MaxConcurrentRoutes        int    `yaml:"maxConcurrentRoutes"`
}

type ClientRunnerConfig struct {
	NumUsers         int     `yaml:"numUsers"`
	TrajectoryDir    string  `yaml:"trajectoryDir"`
	ServerAddr       string  `yaml:"serverAddr"` //should be same as CloudConfig.Address
	NodeInfoFile     string  `yaml:"nodeInfoFile"`
	NodeLocationFile string  `yaml:"nodeLocationFile"`
	NumVideos        int     `yaml:"numVideos"`
	VideoFile        string  `yaml:"videoFile"`
	OutputFile       string  `yaml:"outputFile"`
	Distribution     string  `yaml:"distribution"`
	Benchmark2       string  `yaml:"benchmark2"`
	Duration         float64 `yaml:"duration"`
}

func LoadClientConfig(path string) (*ClientRunnerConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := &ClientRunnerConfig{}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}
