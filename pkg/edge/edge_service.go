package edge

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
)

// EdgeService implements the EdgeServiceServer interface for the edge node.
type EdgeService struct {
	proto.UnimplementedEdgeServiceServer

	config *common.EdgeConfig

	manager *DeliveryManager

	contactHistory map[string][]float64 // routeId -> [[startTime, endTime], ...]
	contactMutex   sync.Mutex
}

func NewEdgeService(config *common.EdgeConfig, clockService *common.ClockService) *EdgeService {
	return &EdgeService{
		config:         config,
		manager:        NewDeliveryManager(config, clockService),
		contactHistory: make(map[string][]float64),
	}
}

/*
cloud invokes HandlePrefetchRequest to assign segments to prefetch for a route.
NOTE: The clientrunner serially contacts cloud for every client, which in turn contacts each node,
thus this function is not invoked concurrently.
*/
func (s *EdgeService) HandlePrefetchRequest(ctx context.Context, req *proto.PrefetchRequest) (*proto.PrefetchReply, error) {

	routeInfo := &RouteInfo{
		ClientID:    req.ClientId,
		VideoID:     req.VideoId,
		ArrivalTime: req.ArrivalTime,
	}

	segments := make([]*SegmentInfo, 0)
	for _, segment := range req.Segments {
		segments = append(segments, &SegmentInfo{
			ID:           segment.SegmentId,
			Size:         int64(segment.SegmentSize),
			SourceNodeID: req.SegmentSources[segment.SegmentId],
		})
	}
	routeInfo.Segments = segments

	committedSegments := s.manager.AddRoute(routeInfo)

	return &proto.PrefetchReply{
		ClientId:   req.ClientId,
		SegmentIds: committedSegments,
	}, nil
}

/*
GetSegment serves segment data to clients.
3 cases:
 1. Retrieve available segments from the edge node.
 2. Download a specific segment from the edge node.
 3. Disconnect from the edge node.

NOTE: this function eliminates the entire contentserver.go in old code.
*/
func (s *EdgeService) GetSegment(ctx context.Context, req *proto.SegmentRequest) (*proto.SegmentResponse, error) {

	response := &proto.SegmentResponse{}
	response.Status = "Success"
	glog.Infof("Got segment %s request from client %s", req.SegmentId, req.ClientId)
	if req.Remove { // case 3 - disconnect request
		s.contactMutex.Lock()
		delete(s.contactHistory, req.ClientId)
		s.contactMutex.Unlock()
	} else if len(req.SegmentId) == 0 { // case 1 - first contact request
		// this is the first contact request
		segmentIds := s.manager.GetAllSegments(req.ClientId)
		if len(segmentIds) == 0 {
			response.Status = "no segments available"
		} else {
			if s.canMakeContact(req.ClientId, req.StartTime, req.EndTime) {
				for _, segId := range segmentIds {
					response.Segments = append(response.Segments, segId)
				}
			} else {
				response.Status = "node busy"
			}
		}
	} else { // case 2 - segment request
		segment, err := s.manager.GetSegment(req.VideoId, req.SegmentId, req.ClientId, req.IsEdge)
		if err == nil && segment != nil {
			segmentID := segment.segmentID
			response.Status = "segment found"
			response.SegmentFound = true
			response.Segments = append(response.Segments, segmentID)
			glog.Infof("Found segment%s", req.SegmentId)
		} else {
			response.Status = "segment not found"
		}
	}
	return response, nil
}

/*
Ideally, cloud makes sure that a node is not assigned more than MaxConcurrentRoutes clients.
This function is useless in this case.
*/

func (s *EdgeService) canMakeContact(routeId string, start, end float64) bool {
	s.contactMutex.Lock()
	defer s.contactMutex.Unlock()

	isBusy := false
	activeClientCount := 0
	for _, interval := range s.contactHistory {
		if end > interval[0] && start < interval[1] {
			activeClientCount++
		}
		if activeClientCount >= s.config.MaxConcurrentRoutes {
			isBusy = true
			break
		}
	}

	if !isBusy {
		s.contactHistory[routeId] = []float64{start, end}
	}
	return !isBusy
}

// FlushStats writes delivery manager stats (bytesFromCloud, bytesFromPeer) to the given file path.
// Call this on shutdown (e.g. on SIGINT) to persist stats.
func (s *EdgeService) FlushStats(filePath string) error {
	stats := s.manager.GetStats()
	bytesFromCloud := stats.BytesFromCloud
	bytesFromPeer := stats.BytesFromPeer
	bytesFromCache := stats.BytesFromCache
	data := fmt.Sprintf("bytesFromCloud,bytesFromPeer,bytesFromCache\n%d,%d,%d\n", bytesFromCloud, bytesFromPeer, bytesFromCache)
	err := os.WriteFile(filePath, []byte(data), 0644)
	if err != nil {
		return err
	}

	data = "videoID,frequency\n"
	for videoID, frequency := range stats.videoFrequency {
		data += fmt.Sprintf("%s,%d\n", videoID, frequency)
	}
	err = os.WriteFile(filePath+".videoFrequency", []byte(data), 0644)
	if err != nil {
		return err
	}

	data = "sizeLogs,pendingPrefetchSizeLogs,prefetchSkippedFullBackhaulLogs,prefetchSkippedFullCacheLogs\n"
	for i := range len(stats.SizeLogs) {
		data += fmt.Sprintf("%d,%d,%d,%d\n", stats.SizeLogs[i], stats.PendingPrefetchSizeLogs[i], stats.prefetchSkippedFullBackhaulLogs[i], stats.prefetchSkippedFullCacheLogs[i])
	}
	return os.WriteFile(filePath+".size", []byte(data), 0644)
}
