package cloud

import (
	"math"
	"sync"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
)

type NodeStatus struct {
	id        string
	busyTimes [][]float64 // [[start_time, end_time]] each pair represents a period of time when the node is busy serving a client.
	mu        sync.Mutex  // NOTE: IMO this is not needed for the simulation
	info      *common.EdgeNode

	currentAssignments map[string]float64 // all segments currently assigned. segment ID -> expected end time of prefetching segment at node.
}

/*
Returns true if node can simultaneously serve at most maxConcurrentRoutes routes.
Does not append to busyTimes, only checks if the node can serve the request.
*/
func (n *NodeStatus) CanServe(arrivalTime float64, contactTime float64, maxConcurrentRoutes int, currentTime float64) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	glog.Infof("node: %s | currentTime: %f | busyTimes: %v", n.id, currentTime, n.busyTimes)
	// prune busy times that are in the past.
	newBusyTimes := make([][]float64, 0)
	for _, busyTime := range n.busyTimes {
		if busyTime[1] > currentTime {
			newBusyTimes = append(newBusyTimes, busyTime)
		}
	}
	n.busyTimes = newBusyTimes

	// check if node can serve request
	endTime := arrivalTime + contactTime
	count := 0
	for _, busyTime := range n.busyTimes {
		if arrivalTime <= busyTime[1] && endTime >= busyTime[0] {
			count++
			if count >= maxConcurrentRoutes {
				return false
			}
		}
	}
	return true
}

func (n *NodeStatus) GetAvailableDeliveryBytes(nodeContactDetails NodeContactDetails) float64 {
	n.mu.Lock()
	defer n.mu.Unlock()

	numPoints := len(nodeContactDetails.contactPoints)

	if numPoints == 0 {
		return float64(0)
	}

	availableBits := float64(0)
	for i := 1; i < numPoints; i++ {
		prevDist := int(math.Ceil(nodeContactDetails.contactPoints[i-1].Dist))

		bw := n.info.GetDownloadSpeedAtDistance(prevDist)
		elapsedTime := max(1, nodeContactDetails.contactPoints[i].Time-nodeContactDetails.contactPoints[i-1].Time)
		availableBits += bw * elapsedTime

		// TODO: remove debug
		lat, lon := nodeContactDetails.contactPoints[i].Lat, nodeContactDetails.contactPoints[i].Lon
		glog.Infof("node: %s | next point: (%f,%f) | prevDist: %d | contactTime: %f | bw@prevDist: %f",
			n.id,
			lat, lon,
			prevDist,
			elapsedTime,
			bw)
	}

	// handle last point
	prevDist := int(nodeContactDetails.contactPoints[numPoints-1].Dist)
	bw := n.info.GetDownloadSpeedAtDistance(prevDist)
	availableBits += bw * 1 // 1 second of contact time.

	// TODO: remove debug
	lat, lon := nodeContactDetails.contactPoints[numPoints-1].Lat, nodeContactDetails.contactPoints[numPoints-1].Lon
	glog.Infof("node: %s | next point: (%f,%f) | prevDist: %d | contactTime: %f | bw@prevDist: %f",
		n.id,
		lat, lon,
		prevDist,
		1.0,
		bw)

	return availableBits / 8 // convert to bytes
}

/*
Some segment assignments are likely to have been prefetched at node by currentTime.
We only approximate the prefech completition time and prune such segments.
*/
func (n *NodeStatus) pruneStaleAssignments(currentTime float64) {
	segIds := make([]string, 0)
	for id, _ := range n.currentAssignments {
		segIds = append(segIds, id)
	}
	for _, id := range segIds {
		if n.currentAssignments[id] < currentTime {
			delete(n.currentAssignments, id)
		}
	}
}

func (n *NodeStatus) FilterSegments(assignment *SegmentAssignment, currentTime float64) {
	n.mu.Lock()
	defer n.mu.Unlock()
	filteredSegments := make([]Segment, 0)

	n.pruneStaleAssignments(currentTime)

	// find earliest time to start prefetching the current assignment.
	// Can be done when all current prefetches are completed.
	earliestStartTime := float64(0)
	for _, completionTime := range n.currentAssignments {
		earliestStartTime = max(earliestStartTime, completionTime)
	}
	assignment.earliestPrefetchStartTime = earliestStartTime

	for _, segment := range assignment.segments {
		timeToPrefetch := (segment.Size * 8) / common.BandwidthToSource(segment.Location)
		if earliestStartTime+timeToPrefetch >= assignment.arrivalTime {
			break
		}
		filteredSegments = append(filteredSegments, segment)
		earliestStartTime = earliestStartTime + timeToPrefetch
	}
	assignment.segments = filteredSegments
}

/*
- Updates prefetch completition times for future requests.
- Finalizes the segments to node assignment, ultimately informed to client.
- Updates busy times for the node.
*/
func (n *NodeStatus) UpdateStatus(assignment *SegmentAssignment, committedSegments []string, currentTime, arrivalTime, contactTime float64) {
	n.mu.Lock()
	defer n.mu.Unlock()

	committedSegmentSet := make(map[string]bool)
	for _, segId := range committedSegments {
		committedSegmentSet[segId] = true
	}

	finalSegments := make([]Segment, 0)

	earliestPrefetchStartTime := assignment.earliestPrefetchStartTime
	for _, segment := range assignment.segments {
		if committedSegmentSet[segment.ID] {
			timeToPrefetch := (segment.Size * 8) / common.BandwidthToSource(segment.Location)
			n.currentAssignments[segment.ID] = earliestPrefetchStartTime + timeToPrefetch
			earliestPrefetchStartTime += timeToPrefetch
			finalSegments = append(finalSegments, segment)
		}
	}
	assignment.segments = finalSegments
	if len(finalSegments) > 0 {
		n.busyTimes = append(n.busyTimes, []float64{arrivalTime, arrivalTime + contactTime})
	}
}
