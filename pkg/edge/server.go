package edge

import (
	"log"
	"net"

	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
	"google.golang.org/grpc"
)

type Server struct {
	Config       *common.EdgeConfig
	clockService *common.ClockService
	edgeService  *EdgeService
	grpcServer   *grpc.Server
}

func NewServer(config *common.EdgeConfig) *Server {
	server := &Server{Config: config}
	server.clockService = common.NewClockService()
	server.edgeService = NewEdgeService(config, server.clockService)
	server.grpcServer = grpc.NewServer()

	// Register services
	proto.RegisterClockServiceServer(server.grpcServer, server.clockService)
	proto.RegisterEdgeServiceServer(server.grpcServer, server.edgeService)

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

// FlushStats writes edge delivery stats to the given file path (e.g. on SIGINT).
func (s *Server) FlushStats(filePath string) error {
	return s.edgeService.FlushStats(filePath)
}
