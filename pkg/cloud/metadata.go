package cloud

/*
Contains Redis wrapper to manage metadata pertaining to geohashed nodes and videos.
NOTE: data is added to redis by a python scripts:
data_uploader.py

Also contains metadata pertaining to segment source selection and book keeping.
*/

import (
	"context"
	"math/rand"
	"strconv"

	"github.com/golang/glog"
	"github.com/redis/go-redis/v9"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
)

var ctx = context.Background()

const (
	SegmentRetrievalModeAll2All string = "all2all"
	SegmentRetrievalModeCurNbr  string = "curNbr"
	SegmentRetrievalModeAllNbr  string = "allNbr"
	SegmentRetrievalModeLocal   string = "local"
	SegmentRetrievalModeNoCache string = "noCache"

	// NOTE: need to test the sensitivity of the book keeping mode.
	BookKeepingModeRecent    string = "recent"    // keeps only the most recent source of segment.
	BookKeepingModeEvictions string = "evictions" // keeps all sources of segment, removing sources based on sendPrefetchAssignment response from node when EdgeConfig.ProcastinationProportion is 0.
)

type MetadataManager struct {
	redisClient *redis.Client
}

type NodeContactDetails struct {
	ID          string
	arrivalTime float64 // timestamp in the route file.
	contactTime float64 // timestamp in the route file.
}

type Segment struct {
	ID              string
	PopularityScore float64
	Size            float64 // in Bytes
	LastAccessed    int64   // TODO: unused. remove this field.
	Location        string  // source node (cloud or edge). used by prefetch manager.
}

type VideoInfo struct {
	ID       string
	Segments []Segment

	// for segment source selection
	bookKeepingMode            string
	segmentSourceSelectionMode string
	segmentIDToSourceMap       map[string][]string        // segmentID -> [sourceNodeID]
	allRouteNbrMap             map[string]map[string]bool // nodeID -> {neighborNodeID -> bool} used for allNbr mode.
}

func NewMetadataManager(redisAddress string) *MetadataManager {

	return &MetadataManager{
		redisClient: redis.NewClient(&redis.Options{
			Addr: redisAddress,
		}),
	}
}

func (n *MetadataManager) GetVideoInfo(videoID string, segmentSourceSelectionMode string, bookKeepingMode string) *VideoInfo {
	segment_names, err := n.redisClient.LRange(ctx, videoID, 0, -1).Result()
	if err != nil {
		glog.Errorf("Error getting segment names: %v", err)
		return nil
	}

	segments := make([]Segment, 0)
	for _, segment_name := range segment_names {
		segment_map, err := n.redisClient.HGetAll(ctx, segment_name).Result()
		if err != nil {
			glog.Errorf("Error getting segment: %v", err)
			return nil
		}
		popularity_score, err := strconv.ParseFloat(segment_map["popularity_score"], 64)
		size, err := strconv.ParseFloat(segment_map["size"], 64)
		last_accessed, err := strconv.ParseInt(segment_map["last_accessed"], 10, 64)

		segment := Segment{
			ID:              segment_name,
			PopularityScore: popularity_score,
			Size:            size,
			LastAccessed:    last_accessed,
		}
		segments = append(segments, segment)
	}

	return &VideoInfo{
		ID:                         videoID,
		Segments:                   segments,
		bookKeepingMode:            bookKeepingMode,
		segmentSourceSelectionMode: segmentSourceSelectionMode,
		segmentIDToSourceMap:       make(map[string][]string),
		allRouteNbrMap:             make(map[string]map[string]bool),
	}
}

/*
Returns a series of nodes corresponding to the route.
*/
func (n *MetadataManager) GetNearestNodes(route *proto.Route) []NodeContactDetails {

	nodenames := make([]string, 0)
	for _, point := range route.Points {
		nearestNode := n.getNearestNode(point)
		nodenames = append(nodenames, nearestNode)
	}

	emptyNode := NodeContactDetails{ID: "", arrivalTime: 0, contactTime: 0}
	lastNode := emptyNode
	nodes := make([]NodeContactDetails, 0)

	// process series of nodes to obain for each node-arrival and contact times
	for i, nodename := range nodenames {

		if lastNode.ID == "" && nodename != "" {
			lastNode = NodeContactDetails{ID: nodename, arrivalTime: route.Points[i].Time}
		}

		if nodename != lastNode.ID {
			lastNode.contactTime = route.Points[i].Time - lastNode.arrivalTime
			nodes = append(nodes, lastNode)
			if nodename != "" {
				lastNode = NodeContactDetails{ID: nodename, arrivalTime: route.Points[i].Time}
			} else {
				lastNode = emptyNode
			}
		}
	}

	// Don't forget the last node
	if lastNode.ID != "" {
		lastNode.contactTime = route.Points[len(route.Points)-1].Time - lastNode.arrivalTime
		nodes = append(nodes, lastNode)
	}

	return nodes
}

const (
	radius = float64(30) // 30 meters
)

func (n *MetadataManager) getNearestNode(point *proto.Coordinate) string {
	key := "nodes"

	query := &redis.GeoRadiusQuery{
		Radius:    radius,
		Unit:      "m",
		WithDist:  false,
		WithCoord: false,
	}

	members, err := n.redisClient.GeoRadius(ctx, key, point.X, point.Y, query).Result()
	if err != nil {
		glog.Errorf("Error getting nearest node: %v", err)
	}
	if len(members) == 0 {
		return ""
	}
	return members[0].Name
}

/*
Optimal segment source depends on how nodes are connected.
There are 5 possible ways to connect nodes:
1. All2All: all nodes are connected to all other nodes.
2. CurNbr: only current route neighbors are connected.
3. AllNbr: all nodes are connected to all other nodes.
4. Local: No nodes are connected.
5. NoCache: no cache is used. To test the sensitivity to cache size. This indicates a zero-size cache.
*/
func (v *VideoInfo) GetOptimalSegmentSourceNode(targetNodeID string, segmentID string, neighborNodes []NodeContactDetails) string {

	switch v.segmentSourceSelectionMode {

	case SegmentRetrievalModeAll2All:
		sources := v.segmentIDToSourceMap[segmentID]
		if len(sources) == 0 {
			return "cloud"
		}
		i := rand.Intn(len(sources))
		return sources[i]

	case SegmentRetrievalModeCurNbr:
		sources := v.segmentIDToSourceMap[segmentID]
		if len(sources) == 0 {
			return "cloud"
		}

		// neigbor set only includes current route neighbors
		neigborSet := make(map[string]bool)
		for _, nbr := range neighborNodes {
			neigborSet[nbr.ID] = true
		}

		// obtain candidate sources for the segments
		candidates := make([]string, 0)
		for _, source := range sources {
			if neigborSet[source] {
				candidates = append(candidates, source)
			}
		}
		if len(candidates) == 0 {
			return "cloud"
		}
		i := rand.Intn(len(candidates))
		return candidates[i]

	case SegmentRetrievalModeAllNbr:
		sources := v.segmentIDToSourceMap[segmentID]
		if len(sources) == 0 {
			return "cloud"
		}

		// neigbor set includes history of all neighbor nodes
		if _, ok := v.allRouteNbrMap[targetNodeID]; !ok {
			v.allRouteNbrMap[targetNodeID] = make(map[string]bool)
		}
		for _, nbr := range neighborNodes {
			v.allRouteNbrMap[targetNodeID][nbr.ID] = true
		}
		neigborSet := v.allRouteNbrMap[targetNodeID]

		// obtain candidate sources for the segments
		candidates := make([]string, 0)
		for _, source := range sources {
			if neigborSet[source] {
				candidates = append(candidates, source)
			}
		}
		if len(candidates) == 0 {
			return "cloud"
		}
		i := rand.Intn(len(candidates))
		return candidates[i]

	case SegmentRetrievalModeLocal:
		return targetNodeID

	case SegmentRetrievalModeNoCache:
		return "cloud"
	}
	return "cloud"
}

/*
This is a best effort approach to get the a source node for segment. Ultimately, the edge node uses the source as a hint or retrives it from the CDN (cloud)
There are 2 implementations.
1. BookKeepingModeRecent: keeps only the most recent source of segment.
2. BookKeepingModeEvictions: keeps all sources of segment, but evicts segments based on sendPrefetchAssignment response from node.
*/
func (vi *VideoInfo) UpdateSegmentSourceMap(targetNodeID string, committedSegments []string, evictedSegments []string) {

	switch vi.bookKeepingMode {
	case BookKeepingModeRecent:
		for _, segId := range committedSegments {
			vi.segmentIDToSourceMap[segId] = []string{targetNodeID}
		}
	case BookKeepingModeEvictions:
		// TODO: this does not work with procrastination logic. We need an out of band mechanism to track evicted segments from nodes.
		for _, segId := range committedSegments {
			vi.segmentIDToSourceMap[segId] = append(vi.segmentIDToSourceMap[segId], targetNodeID)
		}
		for _, segId := range evictedSegments {
			delete(vi.segmentIDToSourceMap, segId)
		}
	}

}
