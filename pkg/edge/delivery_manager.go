package edge

import (
	"container/heap"
	"context"
	"errors"
	"math"
	"sync"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type SegmentInfo struct {
	ID           string
	Size         int64
	SourceNodeID string
}

type RouteInfo struct {
	ClientID    string
	ArrivalTime float64
	VideoID     string
	Segments    []*SegmentInfo
}

type DeliveryManager struct {
	nodeID   string
	clients  map[string]*RouteInfo
	routesMu sync.RWMutex
	cache    *SegmentCache

	prefetchQueue            *common.PriorityQueue
	prefetchQueueMutex       sync.Mutex
	pendingPrefetchSize      int64
	procastinationProportion float64

	linkAvailabilityMutex sync.Mutex
	linkAvailability      map[string]float64 // sourceNodeID -> prefetch completion time i.e., when link will be available again.
	linkUsage             map[string]float64 // sourceNodeID -> bytes transferred.

	missedDeliveryThreshold float64
	skipReassignment        bool

	edgeNodes    map[string]*common.EdgeNode
	cloudAddress string

	evictedSegmentsMutex sync.Mutex
	evictedSegments      [][]string

	clock *common.ClockService

	// stats
	stats DMStats
}

type DMStats struct {
	BytesFromCloud                  int64
	BytesFromPeer                   int64
	BytesFromCache                  int64
	SizeLogs                        []int64
	PendingPrefetchSizeLogs         []int64
	prefetchSkippedFullBackhaulLogs []int64
	prefetchSkippedFullCacheLogs    []int64

	videoFrequency map[string]int64
}

func (dm *DeliveryManager) GetStats() DMStats {
	dm.stats.videoFrequency = dm.cache.GetVideoFrequency()
	return dm.stats
}

func NewDeliveryManager(config *common.EdgeConfig, clockService *common.ClockService) *DeliveryManager {
	deliveryManager := &DeliveryManager{
		nodeID:                   config.NodeID,
		cloudAddress:             config.CloudAddress,
		missedDeliveryThreshold:  float64(config.MissedDeliveryThreshold),
		skipReassignment:         config.SkipReassignment,
		clock:                    clockService,
		clients:                  make(map[string]*RouteInfo),
		prefetchQueue:            &common.PriorityQueue{},
		prefetchQueueMutex:       sync.Mutex{},
		pendingPrefetchSize:      0,
		procastinationProportion: config.ProcastinationProportion,
		evictedSegmentsMutex:     sync.Mutex{},
		evictedSegments:          make([][]string, 0),
		edgeNodes:                make(map[string]*common.EdgeNode),
		linkAvailability:         make(map[string]float64),
		linkUsage:                make(map[string]float64),
	}

	deliveryManager.cache = NewSegmentCache(config.CacheSize, config.CacheType, deliveryManager.clock)

	nodes := common.LoadEdgeNodes(config.NodeFile, config.ModelPath)
	for _, node := range nodes {
		deliveryManager.edgeNodes[node.ID] = node
	}

	go deliveryManager.OverdueRouteMonitor()
	go deliveryManager.prefetchRoutine()
	return deliveryManager
}

/*
Returns all the segment IDs locally available for the given routeId.
*/
func (dm *DeliveryManager) GetAllSegments(clientID string) []string {
	dm.routesMu.RLock()
	defer dm.routesMu.RUnlock()
	segments := make([]string, 0)

	if _, ok := dm.clients[clientID]; !ok {
		glog.Errorf("Client %s not found", clientID)
		return segments
	}

	for _, segment := range dm.clients[clientID].Segments {
		if _, hasSegment := dm.cache.HasSegment(dm.clients[clientID].VideoID, segment.ID); !hasSegment {
			continue
		}
		segments = append(segments, segment.ID)
	}
	return segments
}

/*
Returns the segment metadata for the given segmentID and routeId for client delivery.
The same function is used for missed delivery scenario where the subsequent node prefetches the segment. This is indicated by isEdge flag.
*/
func (dm *DeliveryManager) GetSegment(videoID string, segmentID string, routeID string, isEdge bool) (*SegmentMetadata, error) {
	if !isEdge {
		dm.routesMu.RLock()
		if _, ok := dm.clients[routeID]; !ok {
			glog.Errorf("Route %s not found", routeID)
			return nil, errors.New("route not found")
		}
		dm.routesMu.RUnlock()
	}

	segment, hasSegment := dm.cache.HasSegment(videoID, segmentID)
	if !hasSegment {
		return nil, errors.New("segment not found") // should not happen in normal operation as all available segments are retrieved first using GetAllSegments
	}

	if !isEdge {
		dm.cache.UpdateSegmentStatus(videoID, segmentID, routeID)
	}
	return segment, nil

}

/*
Returns the segments committed for delivery by the edge node along with those evicted for space. Following steps are taken:
1. Check if segments can be prefetched (cache capacity, deadline)
2. Enqueue segments for prefetching based on procrastination proportion.
  - The position in queue is determined by (time left until arrival * procrastination proportion).
  - Heuristic rationale: procrastination delay is scaled to respect the deadline.
  - smaller time left => less procrastination delay.

NOTE:
1. We do not expect concurrent AddRoute calls for the same TokenID.
*/
func (dm *DeliveryManager) AddRoute(routeInfo *RouteInfo) []string {

	dm.routesMu.Lock()
	if _, ok := dm.clients[routeInfo.ClientID]; !ok {
		dm.clients[routeInfo.ClientID] = routeInfo
	}
	dm.routesMu.Unlock()

	availableSpace := dm.cache.GetAvailableFreeSpace()

	glog.Infof("available free space = %d | size of pending prefetches  = %d", availableSpace, dm.pendingPrefetchSize)

	sizeIncEstimate := int64(0)
	committedSegmentsEstimate := make([]*SegmentInfo, 0)
	committedSegmentIDs := make([]string, 0)

	for _, segment := range routeInfo.Segments {

		if segment.Size+sizeIncEstimate > availableSpace {
			glog.Info("Out of cache space.")
			break
		}

		_, isSegmentLocal := dm.cache.HasSegment(routeInfo.VideoID, segment.ID)
		if !isSegmentLocal {
			dm.pendingPrefetchSize += segment.Size
		}

		committedSegmentsEstimate = append(committedSegmentsEstimate, segment)
		committedSegmentIDs = append(committedSegmentIDs, segment.ID)
		sizeIncEstimate += segment.Size
	}
	glog.Infof("Delivery Manager expected to commit %d segments amounting to %d bytes", len(committedSegmentsEstimate), sizeIncEstimate)
	routeInfo.Segments = committedSegmentsEstimate
	dm.enqueueForPrefetch(routeInfo)
	return committedSegmentIDs

}

/*
Checks if there are sufficient link bandwidth to prefetch the segment from the source node.
NOTE: don't know if this has any impact.
*/
func (dm *DeliveryManager) checkLinkAvailability(currentTime float64, segmentSize int64, deadline float64, source string) bool {
	dm.linkAvailabilityMutex.Lock()
	defer dm.linkAvailabilityMutex.Unlock()

	if _, ok := dm.linkAvailability[source]; !ok {
		dm.linkAvailability[source] = currentTime
	}
	dm.linkAvailability[source] = math.Max(dm.linkAvailability[source], currentTime)

	prefetchTime := float64(segmentSize*8) / common.BandwidthToSource(source)
	if dm.linkAvailability[source]+prefetchTime < deadline {
		return true
	}
	return false
}

func (dm *DeliveryManager) updateLinkAvailability(currentTime float64, sourceNodeID string, segmentSize int64) {
	dm.linkAvailabilityMutex.Lock()
	defer dm.linkAvailabilityMutex.Unlock()

	prefetchTime := float64(segmentSize*8) / common.BandwidthToSource(sourceNodeID)

	if _, ok := dm.linkAvailability[sourceNodeID]; !ok {
		dm.linkAvailability[sourceNodeID] = currentTime
		dm.linkUsage[sourceNodeID] = 0
	}
	dm.linkAvailability[sourceNodeID] = math.Max(dm.linkAvailability[sourceNodeID], currentTime) + prefetchTime
	dm.linkUsage[sourceNodeID] += float64(segmentSize)
}

/*
This function is asynchrounous, so it could potentially lag behind the current time of clientrunner simulation.
As a failsafe, we can have getallsegments() block to ensure necessary segments are downloaded.
*/
func (dm *DeliveryManager) prefetchRoutine() {
	timeUpdateChannel := dm.clock.GetUpdateChannel()
	for currentTime := range timeUpdateChannel {
		skippedSegmentSize := int64(0)
		skippedSegmentSizeFullCache := int64(0)
		for { // continue until no more routes to prefech in the current time.
			tokenID := dm.dequeueForPrefetch(currentTime)
			if tokenID == "" {
				break
			}
			dm.routesMu.RLock()
			routeInfo, _ := dm.clients[tokenID]
			dm.routesMu.RUnlock()
			totalPrefetchSegSize := int64(0)
			for _, segment := range routeInfo.Segments {
				_, isSegmentLocal := dm.cache.HasSegment(routeInfo.VideoID, segment.ID)

				if !isSegmentLocal {
					if dm.checkLinkAvailability(currentTime, segment.Size, routeInfo.ArrivalTime, segment.SourceNodeID) {
						sourceNodeID := dm.prefetchSegment(routeInfo.ClientID, segment.SourceNodeID, routeInfo.VideoID, segment)
						if sourceNodeID != "" {
							totalPrefetchSegSize += segment.Size
							dm.updateLinkAvailability(currentTime, sourceNodeID, segment.Size)
						} else {
							skippedSegmentSizeFullCache += segment.Size
						}
					} else {
						skippedSegmentSize += segment.Size
					}
				} else {
					dm.stats.BytesFromCache += segment.Size
				}
			}
			dm.pendingPrefetchSize -= totalPrefetchSegSize
		}

		// reuse the prefetch routine to dump logs on cache size.
		dm.stats.SizeLogs = append(dm.stats.SizeLogs, dm.cache.GetCurrentStorageUsed())
		dm.stats.PendingPrefetchSizeLogs = append(dm.stats.PendingPrefetchSizeLogs, dm.pendingPrefetchSize)
		dm.stats.prefetchSkippedFullBackhaulLogs = append(dm.stats.prefetchSkippedFullBackhaulLogs, skippedSegmentSize)
		dm.stats.prefetchSkippedFullCacheLogs = append(dm.stats.prefetchSkippedFullCacheLogs, skippedSegmentSizeFullCache)
	}
}

/*
Returns the actual source of the prefetched segment.
Returns empty string if there is insufficient space.
NOTE: Cloud prefetch is simulated and is the default fallback.
*/
func (dm *DeliveryManager) prefetchSegment(routeID string, sourceNodeID string, videoID string, segment *SegmentInfo) string {

	if sourceNodeID != "cloud" {
		address := dm.edgeNodes[sourceNodeID].Address
		conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			glog.Errorf("Failed to connect to node %s at %s: %v", sourceNodeID, address, err)
			sourceNodeID = "cloud"
		} else {
			defer conn.Close()
			client := proto.NewEdgeServiceClient(conn)
			req := &proto.SegmentRequest{
				SegmentId: segment.ID,
				ClientId:  "",
				VideoId:   videoID,
				IsEdge:    true,
			}
			resp, err := client.GetSegment(context.Background(), req)
			if err != nil {
				glog.Errorf("Failed to get segment %s from node %s: %v", segment.ID, sourceNodeID, err)
				sourceNodeID = "cloud"
			}

			if resp.GetSegmentFound() {
				evicted, err := dm.cache.AddSegment(routeID, videoID, segment.ID, segment.Size)
				if err != nil { // should not happen as we check for space before enqueuing the prefetch.
					glog.Errorf("Insufficent space: failed to add segment %s to cache: %v", segment.ID, err)
					return ""
				}
				if len(evicted) > 0 {
					dm.evictedSegmentsMutex.Lock()
					dm.evictedSegments = append(dm.evictedSegments, evicted...)
					dm.evictedSegmentsMutex.Unlock()
				}
			} else {
				sourceNodeID = "cloud"
			}
		}
	}

	if sourceNodeID == "cloud" {
		// try obtaining it from cloud
		evicted, err := dm.cache.AddSegment(routeID, videoID, segment.ID, segment.Size)
		if err != nil { // should not happen as we check for space before enqueuing the prefetch.
			glog.Errorf("Insufficent space: failed to add segment %s to cache: %v", segment.ID, err)
			return ""
		}
		if len(evicted) > 0 {
			dm.evictedSegmentsMutex.Lock()
			dm.evictedSegments = append(dm.evictedSegments, evicted...)
			dm.evictedSegmentsMutex.Unlock()
		}
		dm.stats.BytesFromCloud += segment.Size
	} else {
		dm.stats.BytesFromPeer += segment.Size
	}
	return sourceNodeID
}

func (dm *DeliveryManager) enqueueForPrefetch(routeInfo *RouteInfo) {

	currentTime := dm.clock.GetCurrentTime()
	procastinationTime := (routeInfo.ArrivalTime - currentTime) * dm.procastinationProportion
	priority := int64(currentTime + math.Round(procastinationTime))

	priorityQueueItem := &common.PriorityQueueItem{
		Value:    routeInfo.ClientID,
		Priority: priority,
	}
	glog.Infof("time: %d | enqueuing clientID: %s | priority: %d | arrival: %d", int(currentTime), routeInfo.ClientID, int(priority), int(routeInfo.ArrivalTime))

	dm.prefetchQueueMutex.Lock()
	heap.Push(dm.prefetchQueue, priorityQueueItem)
	dm.prefetchQueueMutex.Unlock()
}

/*
Dequeues and returns the next tokenID/routeID to prefetch if it is due.
*/
func (dm *DeliveryManager) dequeueForPrefetch(currentTime float64) string {
	dm.prefetchQueueMutex.Lock()
	defer dm.prefetchQueueMutex.Unlock()
	if dm.prefetchQueue.Len() == 0 {
		return ""
	}
	item := dm.prefetchQueue.Top().(*common.PriorityQueueItem)
	if item.Priority <= int64(currentTime) {
		heap.Pop(dm.prefetchQueue)
		return item.Value.(string)
	}
	return ""
}

func (dm *DeliveryManager) OverdueRouteMonitor() {

	conn, err := grpc.NewClient(dm.cloudAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		glog.Fatalf("Failed to connect to cloud at %s: %v", dm.cloudAddress, err)
		return
	}
	timeUpdateChannel := dm.clock.GetUpdateChannel()
	for currentTime := range timeUpdateChannel {
		overdueRoutes := dm.getOverdueRoutes(currentTime, dm.missedDeliveryThreshold)

		if dm.skipReassignment {
			break
		}

		for _, routeInfo := range overdueRoutes {
			segments := make([]*proto.Segment, 0)
			for _, segment := range routeInfo.Segments {
				segments = append(segments, &proto.Segment{
					SegmentId:   segment.ID,
					SegmentSize: int32(segment.Size),
				})
			}
			missedDeliveryRequest := &proto.MissedDeliveryRequest{
				ClientId: routeInfo.ClientID,
				Segments: segments,
				NodeId:   dm.nodeID,
			}
			client := proto.NewCVServiceClient(conn)
			_, err = client.HandleCVRequest(context.Background(), &proto.CVRequest{
				Request: &proto.CVRequest_Misseddeliveryrequest{
					Misseddeliveryrequest: missedDeliveryRequest,
				},
			})
			if err != nil {
				glog.Errorf("Failed to handle missed delivery request for route %s: %v", routeInfo.ClientID, err)
			}
		}
	}
	conn.Close()
}

func (dm *DeliveryManager) getOverdueRoutes(currentTime float64, threshold float64) []*RouteInfo {
	routes := make([]*RouteInfo, 0)
	dm.routesMu.RLock()
	defer dm.routesMu.RUnlock()
	for _, routeInfo := range dm.clients {

		deadline := routeInfo.ArrivalTime + threshold

		if currentTime > deadline {

			segments := make([]*SegmentInfo, 0)

			for _, segment := range routeInfo.Segments {
				if dm.cache.SegmentStatus(routeInfo.VideoID, segment.ID, routeInfo.ClientID) != SegmentDelivered {
					segments = append(segments, segment)
					dm.cache.UpdateSegmentStatus(routeInfo.VideoID, segment.ID, routeInfo.ClientID)
				}
			}

			if len(segments) > 0 {
				routes = append(routes, &RouteInfo{
					ClientID:    routeInfo.ClientID,
					ArrivalTime: routeInfo.ArrivalTime,
					VideoID:     routeInfo.VideoID,
					Segments:    segments,
				})
			}
		}
	}
	return routes
}
