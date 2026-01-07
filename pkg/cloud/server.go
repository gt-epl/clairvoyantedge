package cloud

import (
	"log"
	"net"

	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
	"google.golang.org/grpc"
)

type Server struct {
	Config       *common.CloudConfig
	clockService *common.ClockService
	cvService    *CVService
	grpcServer   *grpc.Server
}

func NewServer(config *common.CloudConfig) *Server {
	server := &Server{Config: config}
	server.clockService = common.NewClockService()
	server.cvService = NewCVService(config, server.clockService)
	server.grpcServer = grpc.NewServer()

	// Register services
	proto.RegisterClockServiceServer(server.grpcServer, server.clockService)
	proto.RegisterCVServiceServer(server.grpcServer, server.cvService)

	return server
}

func (s *Server) Start() {
	lis, err := net.Listen("tcp", s.Config.Address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on %s", s.Config.Address)
	if err := s.grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
