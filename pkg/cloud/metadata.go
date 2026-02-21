package cloud

/*
Contains Redis wrapper to manage metadata pertaining to geohashed nodes and videos.
NOTE: data is added to redis by a python scripts: load_video_info.py and load_node_info.py

Also contains metadata pertaining to segment source selection and book keeping.
*/

import (
	"context"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"sync"

	"github.com/golang/glog"
	"github.com/redis/go-redis/v9"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
)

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
	videoMap    map[string]*VideoInfo // videoID -> VideoInfo. The current RegisterWithCloud function is sequential so this is not concurrent safe.
}

type ContactPoint struct {
	Dist float64
	Lat  float64
	Lon  float64
	Time float64
}

type NodeContactDetails struct {
	ID            string
	arrivalTime   float64 // timestamp in the route file.
	contactTime   float64 // timestamp in the route file.
	contactPoints []ContactPoint
}

type Segment struct {
	ID              string
	PopularityScore float64
	Size            float64 // in Bytes
	Location        string  // source node (cloud or edge). used by prefetch manager.
}

type VideoInfo struct {
	ID       string
	Segments []Segment

	mu sync.Mutex // videoinfo access can race during reassignment of segments to nodes, so we need to lock it.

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
		videoMap: make(map[string]*VideoInfo),
	}
}

/*
If it's a new video, it is retrieved from redis and stored in the videoMap.
*/
func (n *MetadataManager) GetVideoInfo(videoID string, segmentSourceSelectionMode string, bookKeepingMode string) *VideoInfo {
	ctx := context.Background()

	if _, ok := n.videoMap[videoID]; ok {
		return n.videoMap[videoID]
	}

	/*
		NOTE: for evaluation simplicity, video0 is always requested from redis so that only one video needs to be stored in redis.
		segments of video0 are emulated as the segments of videoID
	*/
	requestVideoID := "video0"
	segment_names, err := n.redisClient.LRange(ctx, requestVideoID, 0, -1).Result()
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
		if err != nil {
			glog.Errorf("Error getting popularity score: %v", err)
			return nil
		}
		size, err := strconv.ParseFloat(segment_map["size"], 64)
		if err != nil {
			glog.Errorf("Error getting size: %v", err)
			return nil
		}
		segment := Segment{
			ID:              segment_name,
			PopularityScore: popularity_score,
			Size:            size,
		}
		segments = append(segments, segment)
	}

	vi := &VideoInfo{
		ID:                         videoID,
		Segments:                   segments,
		bookKeepingMode:            bookKeepingMode,
		segmentSourceSelectionMode: segmentSourceSelectionMode,
		segmentIDToSourceMap:       make(map[string][]string),
		allRouteNbrMap:             make(map[string]map[string]bool),
	}
	n.videoMap[videoID] = vi
	return vi
}

/*
Returns a series of nodes corresponding to the route.
NOTE:
- We may encounter the same node multiple times in the route. This code handles this by recording it the NodeContactDetails array.
- a single point per node results in 0 contact time, so we bound contact time to 1 second.
*/
func (n *MetadataManager) GetNearestNodes(route *proto.Route) []NodeContactDetails {

	// Define the type as a slice of tuples, i.e., structs with string and float64
	type nodeTuple struct {
		NodeID       string
		ContactPoint ContactPoint
	}
	nodeTuples := make([]nodeTuple, 0)
	for _, point := range route.Points {
		nearestNodeID, dist, _ := n.getNearestNode(point)

		//TODO: remove debug
		//if nearestNodeID != "" {
		//	glog.Infof("nearestNodeID: %s | coord: (%f,%f) | point: (%f,%f) | dist: %f", nearestNodeID, coord.Lat, coord.Lon, point.Latitude, point.Longitude, dist)
		//}

		nodeTuples = append(nodeTuples, nodeTuple{NodeID: nearestNodeID, ContactPoint: ContactPoint{Dist: dist, Lat: point.Latitude, Lon: point.Longitude, Time: point.Time}})
	}

	emptyNode := NodeContactDetails{ID: "", arrivalTime: 0, contactTime: 0}
	prevNode := emptyNode
	nodes := make([]NodeContactDetails, 0)

	// process series of nodes to obtain for each node-arrival and contact times
	for i, nodeTuple := range nodeTuples {

		if nodeTuple.NodeID != prevNode.ID { // node changed

			if prevNode.ID != emptyNode.ID {
				prevNode.contactTime = math.Max(route.Points[i].Time-prevNode.arrivalTime, 1)
				nodes = append(nodes, prevNode)
			}

			if nodeTuple.NodeID != emptyNode.ID {
				prevNode = NodeContactDetails{ID: nodeTuple.NodeID, arrivalTime: route.Points[i].Time, contactPoints: make([]ContactPoint, 0)}
			} else {
				prevNode = emptyNode
			}
		}

		// add contact point to current node
		if nodeTuple.NodeID != emptyNode.ID {
			// at the end of for loop, nodeTuple.NodeID is the prev node
			prevNode.contactPoints = append(prevNode.contactPoints, nodeTuple.ContactPoint)
		}
	}

	// Don't forget the prev node
	if prevNode.ID != emptyNode.ID {
		prevNode.contactTime = math.Max(route.Points[len(route.Points)-1].Time-prevNode.arrivalTime, 1)
		nodes = append(nodes, prevNode)
	}

	return nodes
}

const (
	MMWAVE_RANGE = float64(30) // 30 meters
)

/*
Returns the nearest node and the distance to the node.
*/
func (n *MetadataManager) getNearestNode(point *proto.Coordinate) (string, float64, common.Coord) {
	key := "nodes"
	ctx := context.Background()

	query := &redis.GeoRadiusQuery{
		Radius:    MMWAVE_RANGE,
		Unit:      "m",
		WithDist:  true,
		WithCoord: true,
	}

	members, err := n.redisClient.GeoRadius(ctx, key, point.Longitude, point.Latitude, query).Result()
	if err != nil {
		glog.Errorf("Error getting nearest node: %v", err)
	}
	if len(members) == 0 {
		return "", -1, common.Coord{}
	}
	return members[0].Name, members[0].Dist, common.Coord{Lat: members[0].Latitude, Lon: members[0].Longitude}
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
	v.mu.Lock()
	defer v.mu.Unlock()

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
	vi.mu.Lock()
	defer vi.mu.Unlock()

	switch vi.bookKeepingMode {
	case BookKeepingModeRecent:
		for _, segId := range committedSegments {
			vi.segmentIDToSourceMap[segId] = []string{targetNodeID}
		}
	case BookKeepingModeEvictions:
		//DEBUG
		glog.Infof("@magic@ UpdateSegmentSourceMap: targetNodeID = %s | len(committedSegments) = %d | len(evictedSegments) = %d", targetNodeID, len(committedSegments), len(evictedSegments))

		// TODO: this does not work with procrastination logic. We need an out of band mechanism to track evicted segments from nodes.
		for _, segId := range committedSegments {
			vi.segmentIDToSourceMap[segId] = append(vi.segmentIDToSourceMap[segId], targetNodeID)
		}
		for _, segId := range evictedSegments {
			if i := slices.Index(vi.segmentIDToSourceMap[segId], targetNodeID); i != -1 {
				vi.segmentIDToSourceMap[segId] = slices.Delete(vi.segmentIDToSourceMap[segId], i, i+1)
			}
		}
	}

}
