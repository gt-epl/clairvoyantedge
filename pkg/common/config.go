package common

import (
	"os"

	"gopkg.in/yaml.v3"
)

type CloudConfig struct {
	Address         string `yaml:"address"`
	NodeInfoFile    string `yaml:"nodeInfoFile"`
	EdgeNetworkType string `yaml:"edgeNetworkType"`
}

type ClientConfig struct {
	NumUsers         int    `yaml:"numUsers"`
	TrajectoryDir    string `yaml:"trajectoryDir"`
	ServerAddr       string `yaml:"serverAddr"`
	NodeLocationFile string `yaml:"nodeLocationFile"`
	NumVideos        int    `yaml:"numVideos"`
	VideoFile        string `yaml:"videoFile"`
	OutputFile       string `yaml:"outputFile"`
	Benchmark2       string `yaml:"benchmark2"`
	Distribution     string `yaml:"distribution"`
	Duration         int64  `yaml:"duration"`
}

func LoadClientConfig(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := &ClientConfig{}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}
