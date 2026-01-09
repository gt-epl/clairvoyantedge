package main

import (
	"flag"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/edge"
)

func main() {
	defer glog.Flush()
	configFile := flag.String("config", "./config/client.yaml", "path to client config file")
	flag.Parse()

	cfg, err := common.LoadConfig[common.EdgeConfig](*configFile)
	if err != nil {
		glog.Fatalf("Failed to load config: %v", err)
	}

	server := edge.NewServer(cfg)
	server.Start()
}
