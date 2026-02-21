package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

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

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	statsFile := "/tmp/" + cfg.NodeID + "_stats.csv"
	go func() {
		<-sigChan
		if err := server.FlushStats(statsFile); err != nil {
			glog.Errorf("Failed to flush stats: %v", err)
		} else {
			glog.Infof("Flushed stats to %s", statsFile)
		}
		glog.Flush()
		os.Exit(0)
	}()

	server.Start()
}
