package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/cloud"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
)

func main() {
	defer glog.Flush()
	configFile := flag.String("config", "", "required: path to client config file")
	flag.Parse()

	if *configFile == "" {
		fmt.Println("Usage: cloud -config <config file>")
		os.Exit(1)
	}

	cfg, err := common.LoadConfig[common.CloudConfig](*configFile)
	if err != nil {
		glog.Fatalf("Failed to load config: %v", err)
	}

	server := cloud.NewServer(cfg)
	server.Start()
}
