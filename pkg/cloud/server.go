package cloud

import (
	"fmt"

	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
)

type Server struct {
	Config *common.CloudConfig
}

func NewServer(config *common.CloudConfig) *Server {
	server := &Server{Config: config}

	return &Server{Config: config}
}

func (s *Server) Start() {
	fmt.Println("Server started")
}
