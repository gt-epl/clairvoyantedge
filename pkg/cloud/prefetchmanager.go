package cloud

import (
	"context"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// per node assignment
type SegmentAssignment struct {
	nodeID                    string
	segments                  []Segment
	arrivalTime               float64
	contactTime               float64
	earliestPrefetchStartTime float64 // is set when deciding how many segments can be prefetched within available backhaul (NodeStatus.filterSegments)
}

type TrajectoryInfo struct {
	tokenID      string
	assignments  []SegmentAssignment
	videoInfo    *VideoInfo
	contactNodes []NodeContactDetails
}

type PrefetchManager struct {
	bookKeepingMode     string
	nodeStatusMap       map[string]*NodeStatus
	trajectoryInfo      map[string]*TrajectoryInfo
	maxConcurrentRoutes int
}

func NewPrefetchManager(config *common.CloudConfig) *PrefetchManager {

	prefetchManager := &PrefetchManager{
		nodeStatusMap:       make(map[string]*NodeStatus),
		maxConcurrentRoutes: config.MaxConcurrentRoutes,
		trajectoryInfo:      make(map[string]*TrajectoryInfo),
	}

	edgeNodes := common.LoadEdgeNodes(config.NodeInfoFile, config.NodeLocationFile)
	for _, node := range edgeNodes {
		prefetchManager.nodeStatusMap[node.ID] = &NodeStatus{
			id:        node.ID,
			info:      node,
			busyTimes: make([][]float64, 0),
		}
	}

	return prefetchManager
}

/*
Main responsibility for the cloud: Assigns segments to nodes along the route.
Simplifying assumption:
Each segment consists of 1 second of video.
The simulated unit of time is 1 second. So segmentIdx corresponds to time in seconds.
This assumption is used to assign segmentIdx that correspond to the arrival time at nodes.
Example: Assume route starts at time 100 seconds, so video starts playing at time 100 seconds.
If node 1 is encountered at 200 seconds, then first segmentIdx to be assigned to node 1 is 200 - 100 = 100.
*/
func (p *PrefetchManager) AssignSegmentsToNodes(videoInfo *VideoInfo, nodes []NodeContactDetails, tokenID string, playbackStartTime float64, currentTime float64) {
	// TODO: assign and return urls to segments.

	if len(nodes) == 0 {
		glog.Errorf("No nodes to assign segments to")
		return
	}

	p.trajectoryInfo[tokenID] = &TrajectoryInfo{
		tokenID:      tokenID,
		assignments:  make([]SegmentAssignment, 0),
		videoInfo:    videoInfo,
		contactNodes: nodes,
	}
	segments := videoInfo.Segments

	segmentIdx := 0
	for _, nodeContactDetail := range nodes {

		if segmentIdx >= len(segments) {
			break
		}

		currentNode := p.nodeStatusMap[nodeContactDetail.ID]

		// Check 1: check if node is overcommitted i.e., serves more than maxConcurrentRoutes routes.
		if !currentNode.canServe(nodeContactDetail.arrivalTime, nodeContactDetail.contactTime, p.maxConcurrentRoutes, currentTime) {
			glog.Infof("token %d: | Node %s is overcommitted, skipping", tokenID, nodeContactDetail.ID)
			continue
		}

		// assigning segments closer to playback, assuming all playback
		playedSegments := nodeContactDetail.arrivalTime - playbackStartTime
		if segmentIdx < int(playedSegments) {
			segmentIdx = int(playedSegments)
		}

		glog.Infof("Assign segment %d to node %s", segmentIdx, nodeContactDetail.ID)

		// Check 2: see if node has enough mmwave bytes for delivery to client.
		bytesAvailable := currentNode.getAvailableDeliveryBytes(nodeContactDetail)
		glog.Infof("Node %s has %d bytes available", nodeContactDetail.ID, bytesAvailable)
		assignedBytes := float64(0)
		assignment := SegmentAssignment{
			segments:    make([]Segment, 0),
			arrivalTime: nodeContactDetail.arrivalTime,
			contactTime: nodeContactDetail.contactTime,
		}

		segCount := 0
		for segmentIdx+segCount < len(segments) {
			if bytesAvailable < segments[segmentIdx].Size {
				glog.Infof("Not enough bytes available to assign segment %d to node %s | assigned %d bytes", segmentIdx, nodeContactDetail.ID, assignedBytes)
				break
			}
			assignedBytes += segments[segmentIdx].Size
			bytesAvailable -= segments[segmentIdx].Size

			segmentSource := videoInfo.getOptimalSegmentSourceNode(nodeContactDetail.ID, segments[segmentIdx].ID, nodes)
			assignment.segments = append(assignment.segments, Segment{
				ID:       segments[segmentIdx].ID,
				Location: segmentSource,
				Size:     segments[segmentIdx].Size,
			})
			segCount++
		}

		// Check 3: filter segments that can be prefetched within the available backhaul bytes within the deadline
		currentNode.filterSegments(&assignment, currentTime)

		// Check 4: Confirm with node if it can serve the segment. limited storage at each node may cause this to fail.
		committedSegments, evictedSegments := p.sendPrefetchAssignment(tokenID, nodeContactDetail.ID, assignment)

		// Other bookkeeping operations.
		// NOTE: assignment is updated with final committed segments which is currently unused. see if this is needed by the client.
		currentNode.updateStatus(&assignment, committedSegments, currentTime)
		videoInfo.updateSegmentSourceMap(nodeContactDetail.ID, committedSegments, evictedSegments)

		segmentIdx += len(committedSegments)

		assignment.nodeID = nodeContactDetail.ID
		p.trajectoryInfo[tokenID].assignments = append(p.trajectoryInfo[tokenID].assignments, assignment)
	}
}

/*
Returns the committed and evicted segments by the edge node.
*/
func (p *PrefetchManager) sendPrefetchAssignment(tokenID string, nodeID string, assignment SegmentAssignment) ([]string, []string) {
	nodeStatus, ok := p.nodeStatusMap[nodeID]
	if !ok {
		glog.Errorf("token %s: Node %s not found in nodeStatusMap", tokenID, nodeID)
		return nil, nil
	}

	if len(assignment.segments) == 0 {
		glog.Infof("token %s: No segments to assign to node %s", tokenID, nodeID)
		return nil, nil
	}

	address := nodeStatus.info.Address
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		glog.Errorf("token %s: Failed to connect to node %s at %s: %v", tokenID, nodeID, address, err)
		return nil, nil
	}
	defer conn.Close()

	client := proto.NewEdgeServerClient(conn)

	// Convert local segments to protobuf segments and build segment_sources map
	protoSegments := make([]*proto.Segment, len(assignment.segments))
	segmentSources := make(map[string]string)
	for i, seg := range assignment.segments {
		protoSegments[i] = &proto.Segment{
			SegmentId:   seg.ID,
			SegmentSize: int32(seg.Size),
		}
		segmentSources[seg.ID] = seg.Location
	}

	req := &proto.DownloadRequest{
		TokenId:        tokenID,
		Segments:       protoSegments,
		SegmentSources: segmentSources,
		ArrivalTime:    assignment.arrivalTime,
		ContactTime:    assignment.contactTime,
	}

	reply, err := client.HandleDownloadRequest(context.Background(), req)
	if err != nil {
		glog.Errorf("token %d: Failed to send prefetch assignment to node %s: %v", tokenID, nodeID, err)
		return nil, nil
	}

	glog.Infof("token %d: Sent prefetch assignment to node %s, committed segments: %d, evicted segments: %d",
		tokenID, nodeID, len(reply.GetSegmentIds()), len(reply.GetEvictedIds()))

	return reply.GetSegmentIds(), reply.GetEvictedIds()
}

/*
Nodes informs the cloud about segments undelivered to client after a deadline. The cloud reassigns missed segments to subsequent nodes.
Current implementation attempts to assign missed segments to the next node with assignments in the trajectory.

NOTE: the original implementation does not seem to care if the missed segment download assignment interfers with other assignments.
Stretch TODO: evaluate if missed segment handling interfers with existing assignments.
*/
func (p *PrefetchManager) ReassignMissedSegments(tokenID string, segments []Segment, nodeID string, timestamp float64) []Segment {
	trajectoryInfo, ok := p.trajectoryInfo[tokenID]
	if !ok {
		glog.Errorf("token %s: No trajectory info found for token %s", tokenID, tokenID)
		return nil
	}

	// get next node with assignments in the trajectory
	i := 0
	for _, assignment := range trajectoryInfo.assignments {
		i++
		if assignment.nodeID == nodeID {
			break
		}
	}
	if i >= len(trajectoryInfo.assignments) {
		glog.Infof("token %s: Last node %s in trajectory", tokenID, nodeID)
		return nil
	}

	nextNodeID := trajectoryInfo.assignments[i].nodeID
	segCount := 0
	videoInfo := trajectoryInfo.videoInfo
	nodes := trajectoryInfo.contactNodes
	assignment := SegmentAssignment{
		segments: make([]Segment, 0),
	}
	var nextNodeContactDetail NodeContactDetails
	for _, contactNode := range nodes {
		if contactNode.ID == nextNodeID {
			nextNodeContactDetail = contactNode
			break
		}
	}

	for _, segment := range segments {
		assignment.segments = append(assignment.segments, Segment{
			ID:       segment.ID,
			Location: nodeID, // the next node can fetch the segment from the previous node if needed.
			Size:     segment.Size,
		})
		segCount++
	}

	committedSegments, evictedSegments := p.sendPrefetchAssignment(tokenID, nextNodeContactDetail.ID, assignment)
	glog.Infof("token %s: Sent prefetch assignment to node %s, committed segments: %d, evicted segments: %d", tokenID, nextNodeContactDetail.ID, len(committedSegments), len(evictedSegments))

	// Other bookkeeping operations.
	// currentNode.updateStatus(&assignment, committedSegments, currentTime)
	videoInfo.updateSegmentSourceMap(nextNodeContactDetail.ID, committedSegments, evictedSegments)

	//TODO: update assignments to reflect.
	// assignment.nodeID = nodeContactDetail.ID
	// p.trajectoryInfo[tokenID].assignments = append(p.trajectoryInfo[tokenID].assignments, assignment)
	return nil
}
