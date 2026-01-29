package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/edge"
)

func main() {
	defer glog.Flush()
	configFile := flag.String("config", "", "required: path to edge config file")
	flag.Parse()

	if *configFile == "" {
		fmt.Println("Usage: edge -config <config file>")
		os.Exit(1)
	}

	cfg, err := common.LoadConfig[common.EdgeConfig](*configFile)
	if err != nil {
		glog.Fatalf("Failed to load config: %v", err)
	}

	server := edge.NewServer(cfg)
	server.Start()
}
