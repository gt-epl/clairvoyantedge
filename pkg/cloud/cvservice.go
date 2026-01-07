package cloud

import (
	"context"
	"fmt"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
)

// CVService implements the CVServiceServer interface for the cloud server.
type CVService struct {
	proto.UnimplementedCVServiceServer

	metadataManager *MetadataManager
	clockService    *common.ClockService // to get current clock
	config          *common.CloudConfig
	prefetchManager *PrefetchManager
}

func NewCVService(config *common.CloudConfig, clockService *common.ClockService) *CVService {
	cvservice := &CVService{
		clockService:    clockService,
		metadataManager: NewMetadataManager(config.RedisAddress),
		config:          config,
		prefetchManager: NewPrefetchManager(config),
	}

	return cvservice
}

func (s *CVService) HandleCVRequest(ctx context.Context, req *proto.CVRequest) (*proto.CVReply, error) {
	switch r := req.GetRequest().(type) {
	case *proto.CVRequest_Videorequest:
		return s.handleVideoRequest(ctx, r.Videorequest)
	case *proto.CVRequest_Misseddeliveryrequest:
		return s.handleMissedDeliveryRequest(ctx, r.Misseddeliveryrequest)
	default:
		return &proto.CVReply{
			Reply: &proto.CVReply_Status{
				Status: &proto.StatusReply{Status: "unknown request type"},
			},
		}, fmt.Errorf("unknown request type")
	}
}

func (s *CVService) handleVideoRequest(ctx context.Context, req *proto.VideoRequest) (*proto.CVReply, error) {
	videoInfo := s.metadataManager.GetVideoInfo(req.VideoId, s.config.SegmentSourceSelectionMode, s.config.BookKeepingMode)
	tokenID := req.Route.RouteId

	videoReply := &proto.VideoReply{
		Urls: []string{},
	}

	if videoInfo != nil {
		nodes := s.metadataManager.GetNearestNodes(req.Route)
		glog.Infof("Number of nodes: %d\n", len(nodes))

		playbackStartTime := req.Route.Points[0].Time

		// This includes getting a confirmation from nodes.
		// Since clientrunner makes a synchronous call for video request, simulation time does not progress until this step is completed.
		// This implies that the every new request indicates advancement of time, making clock service unnecessary.
		s.prefetchManager.AssignSegmentsToNodes(videoInfo, nodes, tokenID, playbackStartTime, s.clockService.GetCurrentTime())

		segmentUrls := make([]string, 0)
		for _, segment := range videoInfo.Segments {
			segmentUrls = append(segmentUrls, segment.ID)
		}

		// for legacy reasons, we call it segmentUrls here that is used by the clientrunners that makes http calls to edge.
		videoReply.Urls = segmentUrls
	}

	return &proto.CVReply{
		Reply: &proto.CVReply_Videoreply{
			Videoreply: videoReply,
		},
	}, nil

}

func (s *CVService) handleMissedDeliveryRequest(ctx context.Context, req *proto.MissedDeliveryRequest) (*proto.CVReply, error) {
	segments := make([]Segment, 0)
	for _, segment := range req.Segments {
		segments = append(segments, Segment{
			ID:   segment.SegmentId,
			Size: float64(segment.SegmentSize),
		})
	}
	s.prefetchManager.ReassignMissedSegments(req.TokenId, segments, req.NodeId, s.clockService.GetCurrentTime())
	return &proto.CVReply{
		Reply: &proto.CVReply_Status{
			Status: &proto.StatusReply{Status: "missed delivery request handled"},
		},
	}, nil
}
