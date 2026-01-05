package main

import (
	"flag"

	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/cloud"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
)

func main() {
	flag.Parse()

	server := cloud.NewServer(&common.CloudConfig{})
	server.Start()
}
