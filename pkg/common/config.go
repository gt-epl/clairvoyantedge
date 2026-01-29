package common

import (
	"fmt"
	"os"

	"github.com/golang/glog"
	"gopkg.in/yaml.v3"
)

type CloudConfig struct {
	Address                    string `yaml:"address"`
	SegmentSourceSelectionMode string `yaml:"segmentSourceSelectionMode"` // how are nodes connected to retrieve segments. see enums in cloud/metadata.go
	BookKeepingMode            string `yaml:"bookKeepingMode"`            // how are segment sources tracked and managed. see enums in cloud/metadata.go
	RedisAddress               string `yaml:"redisAddress"`
	MaxConcurrentRoutes        int    `yaml:"maxConcurrentRoutes"`
	ModelPath                  string `yaml:"modelPath"`
	NodeFile                   string `yaml:"nodeFile"` // CSV file with node info: name,address,model,latitude,longitude
}

type ClientRunnerConfig struct {
	NumUsers      int     `yaml:"numUsers"`
	TrajectoryDir string  `yaml:"trajectoryDir"`
	ServerAddr    string  `yaml:"serverAddr"` //should be same as CloudConfig.Address
	NumVideos     int     `yaml:"numVideos"`  // video ids will be video0, video1, ...
	OutputFile    string  `yaml:"outputFile"`
	Distribution  string  `yaml:"distribution"`
	Duration      float64 `yaml:"duration"`
	ModelPath     string  `yaml:"modelPath"`
	NodeFile      string  `yaml:"nodeFile"` // CSV file with node info: name,address,model,latitude,longitude
}

type EdgeConfig struct {
	NodeID                   string  `yaml:"nodeId"`
	Address                  string  `yaml:"address"`
	CloudAddress             string  `yaml:"cloudAddress"`
	ModelPath                string  `yaml:"modelPath"`
	MissedDeliveryThreshold  int     `yaml:"missedDeliveryThreshold"`
	SkipReassignment         bool    `yaml:"skipReassignment"`
	MaxConcurrentRoutes      int     `yaml:"maxConcurrentRoutes"` // same as CloudConfig.MaxConcurrentRoutes
	CacheSize                int64   `yaml:"cacheSize"`
	CacheType                string  `yaml:"cacheType"`
	ProcastinationProportion float64 `yaml:"procastinationProportion"`
	NodeFile                 string  `yaml:"nodeFile"` // CSV file with node info: name,address,model,latitude,longitude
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

func PrintConfig[T CloudConfig | ClientRunnerConfig | EdgeConfig](config *T) {
	data, err := yaml.Marshal(config)
	if err != nil {
		glog.Fatalf("Failed to marshal config: %v", err)
	}
	fmt.Println(string(data))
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
