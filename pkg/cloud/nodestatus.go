package cloud

import (
	"sync"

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
func (n *NodeStatus) canServe(arrivalTime float64, contactTime float64, maxConcurrentRoutes int, currentTime float64) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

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
		if endTime < busyTime[0] || arrivalTime > busyTime[1] {
			count++
			if count > maxConcurrentRoutes {
				return false
			}
		}
	}
	return true
}

func (n *NodeStatus) getAvailableDeliveryBytes(nodeContactDetails NodeContactDetails) float64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	availableBytes := float64(0)

	return availableBytes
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

func (n *NodeStatus) filterSegments(assignment *SegmentAssignment, currentTime float64) {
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
		timeToPrefetch := (segment.Size * 8) / bandwidthToSource(segment.Location)
		if earliestStartTime+timeToPrefetch >= assignment.arrivalTime {
			break
		}
		filteredSegments = append(filteredSegments, segment)
		earliestStartTime = earliestStartTime + timeToPrefetch
	}
	assignment.segments = filteredSegments
}

/*
Updates prefetch completition times for future requests.
Also finalizes the segments to node assignment, ultimately informed to client.
*/
func (n *NodeStatus) updateStatus(assignment *SegmentAssignment, committedSegments []string, currentTime float64) {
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
			timeToPrefetch := (segment.Size * 8) / bandwidthToSource(segment.Location)
			n.currentAssignments[segment.ID] = earliestPrefetchStartTime + timeToPrefetch
			earliestPrefetchStartTime += timeToPrefetch
			finalSegments = append(finalSegments, segment)
		}
	}
	assignment.segments = finalSegments
}

func bandwidthToSource(source string) float64 {
	if source == "cloud" {
		return 100000000 // 100 Mbps (from cdn)
	} else {
		return 500000000 // 500 Mbps (from edge)
	}
}
