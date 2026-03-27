package common

import (
	"fmt"
	"os"

	"github.com/golang/glog"
	"gopkg.in/yaml.v3"
)

const (
	UserArrivalModeDefault string = "default" // do not change the start time of the client routes.
	UserArrivalModePoisson string = "poisson" // use poisson distribution to decide when client routes start.
	UserArrivalModeUniform string = "uniform" // UNIMPLEMTED: uniformly distribute client routes over the duration.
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
	NumUsers        int     `yaml:"numUsers"`
	UserArrivalMode string  `yaml:"userArrivalMode"` // default, poisson, or uniform
	UserArrivalRate float64 `yaml:"userArrivalRate"` // rate of user arrivals in arrivals per second. Applicable only non-default user arrival modes.
	UserLeadTime    float64 `yaml:"userLeadTime"`    // lead time for user arrivals in seconds. Applicable only non-default user arrival modes.
	TrajectoryDir   string  `yaml:"trajectoryDir"`
	ServerAddr      string  `yaml:"serverAddr"` //should be same as CloudConfig.Address
	NodeFile        string  `yaml:"nodeFile"`   // CSV file with node info: name,address,model,latitude,longitude
	ModelPath       string  `yaml:"modelPath"`
	NumVideos       int     `yaml:"numVideos"` // video ids will be video0, video1, ...
	Distribution    string  `yaml:"distribution"`
	OutputFile      string  `yaml:"outputFile"`
	Duration        float64 `yaml:"duration"`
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
	ProcastinationProportion float64 `yaml:"procastinationProportion"` // how much do we prcrastinate on prefetching? Delay added as a fraction of lead time (time window between request and user arrival)
	NodeFile                 string  `yaml:"nodeFile"`                 // CSV file with node info: name,address,model,latitude,longitude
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

	// If config type is ClientRunnerConfig, set UserArrivalMode to "default" if empty
	switch cfg := any(config).(type) {
	case *ClientRunnerConfig:
		if cfg.UserArrivalMode == "" {
			cfg.UserArrivalMode = UserArrivalModeDefault
		}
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
