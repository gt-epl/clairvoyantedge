package edge

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
)

type Event struct {
	videoID   string
	segmentID string
	routeID   string
	eventType int
	timestamp int64
}

type SegmentMetadata struct {
	segmentID      string
	videoID        string
	segSize        int64
	routeStatusMap map[string]DeliveryStatus // set of route ids that need this segment. False implied segment is delivered.
	timestamp      int64                     // for LRU, not in sync with global time
	popularity     int64                     // for LFU
	evictListIdx   int                       // can be -1 if not in list
}

type DeliveryStatus bool

const (
	SegmentDelivered DeliveryStatus = false
	SegmentNeeded    DeliveryStatus = true
)

const (
	// this is strict lru. objects are tagged as "needed". Only uneeded objects are evicted.
	LRU = "lru"
	LFU = "lfu"
	POP = "pop" // zipf rank based eviction
)

const (
	PushEvent = iota
	TouchEvent
	EvictableEvent
	PopEvent
)

/*
We use a simple cache which stores segments of all videos within the same map.
Encodes segment_id as video_id + '_' + segment_id.
*/
type SegmentCache struct {
	evictable     []string // for lazy eviction. segments that have been delivered are enqueued for eviction.
	segmentMap    map[string]*SegmentMetadata
	size          int64
	currentSize   int64
	evictableSize int64
	cachePolicy   string
	mu            sync.Mutex
	clock         *common.ClockService

	// stats
	currentTimestamp int64
	evictCount       int64
	promoteCount     int64
	acceptCount      int64
	events           []Event // this was used to arrive at the procrastination heuristic.

	// per-video request frequency: counts distinct routes (clients) that requested each video
	videoFrequency   map[string]int64
	videoRoutesSeen  map[string]map[string]bool // videoID -> set of routeIDs seen
}

func NewSegmentCache(size int64, cachetype string, clock *common.ClockService) *SegmentCache {
	segmentCache := &SegmentCache{
		size:             size,
		cachePolicy:      cachetype,
		evictable:        make([]string, 0),
		segmentMap:       make(map[string]*SegmentMetadata),
		currentTimestamp: 0,
		events:           make([]Event, 0),
		clock:            clock,
		videoFrequency:   make(map[string]int64),
		videoRoutesSeen:  make(map[string]map[string]bool),
	}
	return segmentCache
}

func (cache *SegmentCache) HasSegment(videoID string, segmentID string) (*SegmentMetadata, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	segmentKey := fmt.Sprintf("%s_%s", videoID, segmentID)

	segment, ok := cache.segmentMap[segmentKey]
	return segment, ok
}

/*
Returns true when segment is delivered for a route and that route is and moved to evictable list.
Missing segment or route is considered as delivered.
*/
func (cache *SegmentCache) SegmentStatus(videoID string, segmentID string, routeID string) DeliveryStatus {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	segmentKey := fmt.Sprintf("%s_%s", videoID, segmentID)
	segment, keyExists := cache.segmentMap[segmentKey]
	if !keyExists {
		glog.Warningf("segment %s not in cache", segmentKey)
		return SegmentDelivered
	}
	segmentStatus, routeStatusExists := segment.routeStatusMap[routeID]
	if !routeStatusExists {
		// glog.Warningf("no such (segment,route) (%s,%s) in cache", segmentKey, routeID)
		return SegmentDelivered
	}

	return segmentStatus
}

/*
Thread safe method to add a video segment (videoID, segmentID) of size (segmentSize) for a route (routeID) to the cache.
Returns the evicted segments (videoID, segmentID).
*/
func (cache *SegmentCache) AddSegment(routeID string, videoID string, segmentID string, segmentSize int64) ([][]string, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	var evictedKeys []string
	var isFull bool

	segmentKey := fmt.Sprintf("%s_%s", videoID, segmentID)

	// create space in the cache
	if evictedKeys, isFull = cache.isSegmentCacheFull(segmentSize); isFull {
		return nil, errors.New("SegmentCache is full")
	}
	for _, evictedId := range evictedKeys {
		videoId, segmentId := strings.Split(evictedId, "_")[0], strings.Split(evictedId, "_")[1]
		cache.addEvent(videoId, segmentId, "", PopEvent)
	}

	cache.trackVideoRequest(videoID, routeID)

	if _, ok := cache.segmentMap[segmentKey]; !ok {
		cache.segmentMap[segmentKey] = &SegmentMetadata{
			segmentID:      segmentID,
			videoID:        videoID,
			segSize:        segmentSize,
			routeStatusMap: map[string]DeliveryStatus{routeID: SegmentNeeded},
			popularity:     0,
			timestamp:      cache.curTS(),
		}
		cache.currentSize += segmentSize
		cache.addEvent(videoID, segmentID, routeID, PushEvent)
	} else {
		cache.segmentMap[segmentKey].routeStatusMap[routeID] = SegmentNeeded
		cache.segmentMap[segmentKey].popularity += 1
		cache.segmentMap[segmentKey].timestamp = cache.curTS()
		promoted := cache.removeFromEvictable(segmentKey, segmentSize)
		if promoted {
			cache.promoteCount += 1
		}
		cache.addEvent(videoID, segmentID, routeID, TouchEvent)
	}

	evicted := make([][]string, 0)
	for _, evictedId := range evictedKeys {
		videoId, segmentId := strings.Split(evictedId, "_")[0], strings.Split(evictedId, "_")[1]
		evicted = append(evicted, []string{videoId, segmentId})
	}
	return evicted, nil
}

/*
Marks a segment as delivered for a route.
Segment becomes evictable if no other routes need it.
*/
func (cache *SegmentCache) UpdateSegmentStatus(videoID string, segmentID string, routeId string) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	segmentKey := fmt.Sprintf("%s_%s", videoID, segmentID)

	if segMeta, ok := cache.segmentMap[segmentKey]; !ok {
		glog.Errorf("segment=%s does not exist in state", segmentKey)
		return
	} else if _, ok := segMeta.routeStatusMap[routeId]; !ok {
		glog.Errorf("segment=%s, route=%s does not exist in state", segmentKey, routeId)
		return
	}

	delete(cache.segmentMap[segmentKey].routeStatusMap, routeId)
	if len(cache.segmentMap[segmentKey].routeStatusMap) == 0 {
		cache.addToEvictable(cache.segmentMap[segmentKey])
	}
}

func (cache *SegmentCache) GetAvailableFreeSpace() int64 {
	return cache.size - cache.currentSize + cache.evictableSize
}

/*
Removes segment (segmentId) from evictable list if it exists.
Returns true if segment was found and removed.
*/
func (cache *SegmentCache) removeFromEvictable(segmentKey string, segmentSize int64) bool {
	idx := -1
	for i, v := range cache.evictable {
		if v == segmentKey {
			idx = i
			break
		}
	}
	if idx != -1 {
		glog.Infof("Segment %s found in evicatble at pos %d", segmentKey, idx)
		cache.evictableSize -= segmentSize
		cache.evictable = append(cache.evictable[:idx], cache.evictable[idx+1:]...)
		return true
	}
	return false
}

/*
Returns the ID of the first segment that was removed from the evictable list.
Also updates the current size and evictable size of the cache.
*/
func (cache *SegmentCache) pop() (string, error) {
	if len(cache.evictable) == 0 {
		return "", errors.New("Nothing to evict")
	}
	segmentKey := cache.evictable[0]
	cache.currentSize -= cache.segmentMap[segmentKey].segSize
	cache.evictableSize -= cache.segmentMap[segmentKey].segSize
	cache.evictCount += 1
	glog.Infof("deleting segment %s, total evictions = %d currentsize=%d evictable size =%d", segmentKey, cache.evictCount, cache.currentSize, cache.evictableSize)

	delete(cache.segmentMap, segmentKey)
	cache.evictable = cache.evictable[1:]
	return segmentKey, nil
}

/*
Returns false if a segment of size 'excess' can be inserted.
Additionally, returns a list of segments that were evicted.
Only delivered segments are considered for eviction.
*/
func (cache *SegmentCache) isSegmentCacheFull(excess int64) ([]string, bool) {

	if (cache.currentSize - cache.evictableSize + excess) > cache.size {
		return nil, true
	}

	evicted := []string{}
	for (cache.currentSize + excess) > cache.size {
		segmentKey, err := cache.pop()
		if err != nil {
			glog.Errorf("pop() did not find segments to evict")
			return evicted, true
		}
		evicted = append(evicted, segmentKey)
	}
	return evicted, false
}

func (cache *SegmentCache) addEvent(videoID string, segmentID string, routeID string, eventType int) {
	// glog.Infof("time: %d | adding event: %s,%s,%s,%d | free space: %d", cache.curRealTS(), videoID, segmentID, routeID, eventType, cache.size-cache.GetAvailableFreeSpace())

	cache.events = append(cache.events, Event{
		segmentID: segmentID,
		videoID:   videoID,
		routeID:   routeID,
		eventType: eventType,
		timestamp: cache.curRealTS(),
	})
}

/*
Segments added to segmentMap are not removed until delivered. Once delivered, they are evictable.
Evictions are done based on the following policies:
- LRU: least recently used
- LFU: least frequently used
- POP: zipf rank based eviction
*/
func (cache *SegmentCache) addToEvictable(curSeg *SegmentMetadata) {
	segmentKey := fmt.Sprintf("%s_%s", curSeg.videoID, curSeg.segmentID)
	switch cache.cachePolicy {
	case LRU: // MRU segment (earliest timestamp) is in the front of the evictable list
		idx := len(cache.evictable)
		for i, segKey := range cache.evictable { // can swap with binary search
			segTs := cache.segmentMap[segKey].timestamp
			if curSeg.timestamp < segTs {
				idx = i
				break
			}
		}
		cache.evictable = insert(cache.evictable, idx, segmentKey)
		cache.evictableSize += curSeg.segSize
		cache.addEvent(curSeg.videoID, curSeg.segmentID, "", EvictableEvent)
	case LFU:
		var idx int
		for i, segId := range cache.evictable {
			if curSeg.popularity < cache.segmentMap[segId].popularity {
				idx = i
				break
			}
		}
		cache.evictable = insert(cache.evictable, idx, segmentKey)
		cache.evictableSize += curSeg.segSize
		cache.addEvent(curSeg.videoID, curSeg.segmentID, "", EvictableEvent)

	case POP:
		var idx int
		curRank, err := strconv.ParseInt(curSeg.videoID[len("video"):], 10, 64)
		if err != nil {
			glog.Errorf("Error parsing video ID: %v", err)
			return
		}
		for i, segId := range cache.evictable {
			videoId, _ := strings.Split(segId, "_")[0], strings.Split(segId, "_")[1]
			rank, err := strconv.ParseInt(videoId[len("video"):], 10, 64)
			if err != nil {
				glog.Errorf("Error parsing video ID: %v", err)
				return
			}
			if rank > curRank { // higher rank means more popular
				idx = i
				break
			}
		}
		cache.evictable = insert(cache.evictable, idx, segmentKey)
		cache.evictableSize += curSeg.segSize
		cache.addEvent(curSeg.videoID, curSeg.segmentID, "", EvictableEvent)
	}
	glog.Infof("current size=%d evictable size =%d", cache.currentSize, cache.evictableSize)
}

// TODO: refactor stats

func (cache *SegmentCache) curTS() int64 {
	cache.currentTimestamp++
	return cache.currentTimestamp
}

func (cache *SegmentCache) curRealTS() int64 {
	if cache.clock == nil {
		return cache.currentTimestamp
	} else {
		return int64(cache.clock.GetCurrentTime())
	}
}

/*
Utility function to insert a value at a given index in a slice.
*/
func insert(a []string, index int, value string) []string {
	if len(a) == index {
		return append(a, value)
	}
	a = append(a[:index+1], a[index:]...)
	a[index] = value
	return a
}

func (cache *SegmentCache) GetAcceptCount() int64 {
	return cache.acceptCount
}

func (cache *SegmentCache) GetPromoteCount() int64 {
	return cache.promoteCount
}
func (cache *SegmentCache) GetEvictionCount() int64 {
	return cache.evictCount
}
func (cache *SegmentCache) GetCurrentStorageUsed() int64 {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	return cache.currentSize - cache.evictableSize
}

// trackVideoRequest records the first time a given route requests a video,
// incrementing the video's frequency count once per (videoID, routeID) pair.
// Must be called with cache.mu held.
func (cache *SegmentCache) trackVideoRequest(videoID string, routeID string) {
	if _, ok := cache.videoRoutesSeen[videoID]; !ok {
		cache.videoRoutesSeen[videoID] = make(map[string]bool)
	}
	if !cache.videoRoutesSeen[videoID][routeID] {
		cache.videoRoutesSeen[videoID][routeID] = true
		cache.videoFrequency[videoID]++
	}
}

// GetVideoFrequency returns a snapshot of per-video request counts (distinct
// client routes that requested each video) at this edge node.
func (cache *SegmentCache) GetVideoFrequency() map[string]int64 {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	snapshot := make(map[string]int64, len(cache.videoFrequency))
	for k, v := range cache.videoFrequency {
		snapshot[k] = v
	}
	return snapshot
}
