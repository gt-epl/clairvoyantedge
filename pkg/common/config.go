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
	MaxConcurrentRoutes        int    `yaml:"maxConcurrentRoutes"`
	NodeInfoFile               string `yaml:"nodeInfoFile"`     // same as ClientRunnerConfig.NodeInfoFile
	NodeLocationFile           string `yaml:"nodeLocationFile"` // same as ClientRunnerConfig.NodeLocationFile
}

type ClientRunnerConfig struct {
	NumUsers         int     `yaml:"numUsers"`
	TrajectoryDir    string  `yaml:"trajectoryDir"`
	ServerAddr       string  `yaml:"serverAddr"` //should be same as CloudConfig.Address
	NumVideos        int     `yaml:"numVideos"`
	VideoFile        string  `yaml:"videoFile"`
	OutputFile       string  `yaml:"outputFile"`
	Distribution     string  `yaml:"distribution"`
	Benchmark2       string  `yaml:"benchmark2"`
	Duration         float64 `yaml:"duration"`
	NodeInfoFile     string  `yaml:"nodeInfoFile"`
	NodeLocationFile string  `yaml:"nodeLocationFile"`
}

type EdgeConfig struct {
	NodeID                   string  `json:"nodeId"`
	Address                  string  `json:"address"`
	CloudAddress             string  `json:"cloudAddress"`
	ModelFile                string  `json:"modelFile"`
	MissedDeliveryThreshold  int     `json:"missedDeliveryThreshold"`
	MaxConcurrentRoutes      int     `json:"maxConcurrentRoutes"` // same as CloudConfig.MaxConcurrentRoutes
	CacheSize                int64   `json:"cacheSize"`
	CacheType                string  `json:"cacheType"`
	ProcastinationProportion float64 `json:"procastinationProportion"`
	NodeInfoFile             string  `json:"nodeInfoFile"`     // same as ClientRunnerConfig.NodeInfoFile
	NodeLocationFile         string  `json:"nodeLocationFile"` // same as ClientRunnerConfig.NodeLocationFile
}

// LoadConfig loads a YAML config file into the specified config type.
// Usage:
//
//	cloudCfg, err := LoadConfig[CloudConfig]("cloud.yaml")
//	clientCfg, err := LoadConfig[ClientRunnerConfig]("client.yaml")
//	edgeCfg, err := LoadConfig[EdgeConfig]("edge.yaml")
func LoadConfig[T CloudConfig | ClientRunnerConfig | EdgeConfig](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := new(T)

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

/*
hardcoded link speeds.
*/
const (
	CloudBandwidth = 100000000 // 100 Mbps (from cdn)
	EdgeBandwidth  = 500000000 // 500 Mbps (from edge)
)

func BandwidthToSource(source string) float64 {
	if source == "cloud" {
		return CloudBandwidth
	} else {
		return EdgeBandwidth
	}
}
