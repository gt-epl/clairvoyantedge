package clientrunner

import (
	"context"
	"fmt"
	"time"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	serverAddr string
	trajectory *Trajectory
	nodes      []*common.EdgeNode
	video      Video
	id         string
	buffer     Buffer
	scvClient  proto.CVServiceClient //connects to cloud service
	dlInfo     *CurrentDownloadInfo
	stats      *DlStats
	duration   float64
}

/*
Keeps track of contiguous segments downloaded on the client.
*/
type Buffer struct {
	playback      int
	completedUrls []string
	allUrls       []string
}

/* Constructors */
func NewClient(id string, serverAddr string, trajectory *Trajectory, nodes []*common.EdgeNode, video Video, conn *grpc.ClientConn, duration float64) *Client {
	return &Client{serverAddr: serverAddr,
		trajectory: trajectory,
		nodes:      nodes,
		video:      video,
		id:         id,
		scvClient:  proto.NewCVServiceClient(conn),
		duration:   duration,
		dlInfo: &CurrentDownloadInfo{
			availableBits:         0,
			startContact:          0,
			endContact:            0,
			timeOfLastContact:     0,
			lastEdgeNodeDistance:  0,
			lastConnectedEdgeNode: nil,
			bufferedData:          make(map[string]bool),
			tentativeLogs:         make([]DlLog, 0),
		},
		stats: &DlStats{
			pendingBytes:       0,
			receivedBytesCloud: 0,
			receivedBytesEdge:  0,
			dlLogs:             make([]DlLog, 0),
			contactLogs:        make([]DlLog, 0),
			edgeUtilities:      make([]EdgeUtility, 0),
		},
		buffer: Buffer{
			playback:      0,
			completedUrls: make([]string, 0),
			allUrls:       make([]string, 0),
		},
	}
}

/* Public Methods */

func (client *Client) GetStartTime() float64 {
	return client.trajectory.points[0].Timestamp
}

func (client *Client) IsDone(timestamp float64) bool {

	total := len(client.buffer.allUrls)
	completed := len(client.buffer.completedUrls)

	//TODO: check if trajecory ended case accounts for cloud/edge downloads
	return total > 0 && total == completed || client.trajectory.HasEnded()
}

func (client *Client) IsRegistered() bool {
	return len(client.buffer.allUrls) > 0
}

/*
Moves the client forward in time and handles the client's actions:
  - Move the client forward and update the client's position.
  - Update nearest edge node.
  - Update network characteristics.
  - Evaluate if client can connect to an edge node and download data based on bytes available since last position.
  - Downloads from cloud are purely simulated.
  - Downloads from edge nodes are emulated via grpc calls.
*/
func (client *Client) Step(currentTime float64) bool {
	hasClientTimeAdvanced := client.move()
	if client.trajectory.HasEnded() {
		if client.dlInfo.lastConnectedEdgeNode != nil { // still connected to edge node
			//lastBw := client.GetEdgeBandwidth(*(client.dlInfo.lastConnectedEdgeNode), client.dlInfo.lastEdgeNodeDistance)
			glog.Infof("Client %s about to stop. Will finish edge actions with node %s\n", client.id, client.dlInfo.lastConnectedEdgeNode.ID)
			client.makeEdgeRequest(client.dlInfo.lastConnectedEdgeNode)
			client.dlInfo.lastConnectedEdgeNode = nil
		}
		return true //nothing more to do for this client
	}

	// get nearest edge node it can connect to within 40 meters.
	edgeNode, distance := common.GetNearestEdgeNode(client.nodes, client.trajectory.points[client.trajectory.curIdx])

	//TODO: use this for cloud downloads.
	// bw := 4e7 // LTE b/w 40Mbps
	// if distance < 40 /*metres*/ {
	// 	bw = edgeNode.GetDownloadSpeedAtDistance(int(distance))
	// } else {
	// 	edgeNode = nil
	// }

	glog.Infof("client: %s | node %s : (%f,%f) | distance: %f | point: (%f,%f)",
		client.id,
		edgeNode.ID, edgeNode.Location.Lat, edgeNode.Location.Lon,
		distance,
		client.trajectory.points[client.trajectory.curIdx].Lat, client.trajectory.points[client.trajectory.curIdx].Lon)

	if distance > 31 /*meters*/ { // cannot connect to nearest edge node.
		edgeNode = nil
	}

	lastBw := 0.0
	if client.dlInfo.lastConnectedEdgeNode != nil {
		lastBw = client.dlInfo.lastConnectedEdgeNode.GetDownloadSpeedAtDistance(int(client.dlInfo.lastEdgeNodeDistance))
	}

	if (edgeNode == nil) || (client.duration > 0 && currentTime > client.duration) {
		// client can no longer connect to any edge node to download data OR client can no longer continue.

		if client.dlInfo.lastConnectedEdgeNode != nil {
			glog.Infof("Client %s lost contact with %s. Update dl bytes\n", client.id, client.dlInfo.lastConnectedEdgeNode.ID)
			bits := int64(0)
			contactTime := currentTime - client.dlInfo.timeOfLastContact
			if contactTime > 0 {
				bits = int64(lastBw * contactTime)
			}

			// TODO: remove debug
			glog.Infof("node: %s | next point: (%f,%f) | prevDist: %f  | contactTime: %f | bw@prevDist: %f",
				client.dlInfo.lastConnectedEdgeNode.ID,
				client.trajectory.points[client.trajectory.curIdx].Lat, client.trajectory.points[client.trajectory.curIdx].Lon,
				client.dlInfo.lastEdgeNodeDistance,
				contactTime,
				lastBw)

			client.dlInfo.availableBits += bits
			client.makeEdgeRequest(client.dlInfo.lastConnectedEdgeNode)
			client.dlInfo.lastConnectedEdgeNode = nil
		}

		for {
			// download data from cloud if necessary.

			if !hasClientTimeAdvanced {
				break
			}
			if len(client.buffer.completedUrls) >= len(client.buffer.allUrls) {
				// all data has been downloaded.
				break
			}
			if len(client.buffer.completedUrls)-client.buffer.playback >= 1 {
				// we have buffered enough data so no need to download from cloud.
				break
			}

			// Reconcile bufferedData with completedUrls.
			nextUrl := client.buffer.allUrls[len(client.buffer.completedUrls)]
			segmentID := parseSegmentID(nextUrl)
			glog.Infof("client: %s | segment id: %s", client.id, segmentID)
			_, exists := client.dlInfo.bufferedData[segmentID]
			if exists {
				client.buffer.completedUrls = append(client.buffer.completedUrls, nextUrl)
				continue
			}

			// need to get data from cloud now
			val, exists := client.video.segments[segmentID]
			if !exists {
				// should never happen.
				panic("segment " + segmentID + " not found in video: " + client.video.videoId)
			}
			filesize := val.size
			client.stats.receivedBytesCloud += int(filesize)
			client.buffer.completedUrls = append(client.buffer.completedUrls, nextUrl)
			client.dlInfo.bufferedData[segmentID] = true
		}
	} else {
		if client.dlInfo.lastConnectedEdgeNode == nil {
			// no prior edge history so just set contact to current node
			glog.Infof("New request, will just set contact with node %s\n", edgeNode.ID)
			client.dlInfo.availableBits = 0
			client.dlInfo.startContact = currentTime
			client.dlInfo.endContact = currentTime
			client.dlInfo.timeOfLastContact = currentTime
			client.dlInfo.lastEdgeNodeDistance = distance
			client.dlInfo.lastConnectedEdgeNode = edgeNode
			dlLog := DlLog{timestamp: currentTime, edgeNode: client.dlInfo.lastConnectedEdgeNode.ID, bytes: 0}
			client.dlInfo.tentativeLogs = append(client.dlInfo.tentativeLogs, dlLog)

		} else if client.dlInfo.lastConnectedEdgeNode.ID != edgeNode.ID {
			// contact with a different edge node
			glog.Infof("Client %s changing contact from %s to %s\n", client.id, client.dlInfo.lastConnectedEdgeNode.ID, edgeNode.ID)
			client.dlInfo.endContact = currentTime
			contactTime := currentTime - client.dlInfo.timeOfLastContact
			bits := int64(0)
			if contactTime > 0 {
				bits = int64(lastBw * contactTime)
			}

			// TODO: remove debug
			glog.Infof("node: %s | next point: (%f,%f) | prevDist: %f  | contactTime: %f | bw@prevDist: %f",
				client.dlInfo.lastConnectedEdgeNode.ID,
				client.trajectory.points[client.trajectory.curIdx].Lat, client.trajectory.points[client.trajectory.curIdx].Lon,
				client.dlInfo.lastEdgeNodeDistance,
				contactTime,
				lastBw)

			client.dlInfo.availableBits += bits
			client.makeEdgeRequest(client.dlInfo.lastConnectedEdgeNode)

			// reset to new edge node
			client.dlInfo.availableBits = 0
			client.dlInfo.startContact = currentTime
			client.dlInfo.endContact = currentTime
			client.dlInfo.lastConnectedEdgeNode = edgeNode
			client.dlInfo.lastEdgeNodeDistance = distance
			client.dlInfo.timeOfLastContact = currentTime
			client.dlInfo.tentativeLogs = make([]DlLog, 0)
		} else {
			// connected to same edge node: download in progress
			if distance != client.dlInfo.lastEdgeNodeDistance || currentTime != client.dlInfo.timeOfLastContact {
				contactTime := max(1, currentTime-client.dlInfo.timeOfLastContact)
				bits := int64(lastBw * contactTime)

				// TODO: remove debug
				glog.Infof("node: %s | next point: (%f,%f) | prevDist: %f  | contactTime: %f | bw@prevDist: %f",
					client.dlInfo.lastConnectedEdgeNode.ID,
					client.trajectory.points[client.trajectory.curIdx].Lat, client.trajectory.points[client.trajectory.curIdx].Lon,
					client.dlInfo.lastEdgeNodeDistance,
					contactTime,
					lastBw)

				client.dlInfo.availableBits += bits
				client.dlInfo.lastEdgeNodeDistance = distance
				client.dlInfo.timeOfLastContact = currentTime
				client.dlInfo.endContact = currentTime
				dlLog := DlLog{timestamp: currentTime, edgeNode: client.dlInfo.lastConnectedEdgeNode.ID, bytes: bits / 8}
				client.dlInfo.tentativeLogs = append(client.dlInfo.tentativeLogs, dlLog)
			}
		}
	}

	if float64(currentTime) > client.trajectory.points[0].Timestamp && hasClientTimeAdvanced {
		// video playback advances when simulation time is upto date with client and client's time has advanced.
		client.buffer.playback += 1
	}
	return hasClientTimeAdvanced
}

func (client *Client) RegisterWithCloud(serverAddr string, startTime float64) {

	points := make([]*proto.Coordinate, 0)
	for _, p := range client.trajectory.points {
		points = append(points, &proto.Coordinate{Latitude: p.Lat, Longitude: p.Lon, Speed: p.Speed, Time: p.Timestamp})
	}
	route := &proto.Route{Points: points, RouteId: client.trajectory.id}

	req := proto.VideoRequest{ClientId: client.id, VideoId: client.video.videoId, Route: route, Timestamp: int64(startTime)}
	cvreq := &proto.CVRequest{Request: &proto.CVRequest_Videorequest{Videorequest: &req}}

	glog.Infof("cvrequest: cloud: %s | video: %s | timestamp: %.0f", serverAddr, client.video.videoId, startTime)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*120)
	defer cancel()
	resp, err := client.scvClient.HandleCVRequest(ctx, cvreq)
	if err != nil {
		glog.Error(err)
	} else {
		if resp.GetVideoreply() != nil {
			segments := resp.GetVideoreply().Segments
			client.buffer.allUrls = make([]string, 0)
			for _, segment := range segments {
				client.buffer.allUrls = append(client.buffer.allUrls, segment.SegmentId)
				client.video.segments[segment.SegmentId] = Segment{id: segment.SegmentId, size: float64(segment.SegmentSize)}
			}
			glog.Infof("client: %s | len(segments): %d \n", client.id, len(segments))

		} else {
			glog.Errorf("client %s got invalid response for video request", client.id)
		}
	}
}

func (client *Client) GetDlLogs() []string {
	return getDlLogs(client, client.stats.dlLogs)
}

func (client *Client) GetContactLogs() []string {
	return getDlLogs(client, client.stats.contactLogs)
}

func (client *Client) GetUtilLogs() []string {
	loglines := make([]string, 0)
	for _, dlLog := range client.stats.edgeUtilities {

		line := fmt.Sprintf("%s,%s,%d,%d,%d", client.id, dlLog.nodeId, dlLog.numUseful, dlLog.numUseless, dlLog.bytesUseful)
		loglines = append(loglines, line)
	}
	return loglines
}

func (client *Client) PrintStats() string {
	glog.Infof("printing for client %s", client.id)
	return fmt.Sprintf("%s,%d,%d", client.id, client.stats.receivedBytesCloud, client.stats.receivedBytesEdge)

}

/* Private Methods */

func (client *Client) move() bool {
	if client.trajectory.HasEnded() {
		return false
	}
	timeMoved := client.trajectory.Advance()
	if client.trajectory.curIdx%100 == 0 {
		glog.Infof("client: %s | trajectory idx: %d\n", client.id, client.trajectory.curIdx)
	}
	return timeMoved
}

/*
Makes contact with edge node to do one of the following:
  - Retrieve available segments from the edge node.
  - Download a specific segment from the edge node.
  - Disconnect from the edge node.

Notes:
  - In simulation, stats are updated by evaluating for the (start,end) time period at end i.e., after the client has moved for end-start seconds.
  - retrieved segments may not be contiguous.
*/
func (client *Client) makeEdgeRequest(edgeNode *common.EdgeNode) {
	var bytesDownloaded int64

	if edgeNode == nil {
		return
	}

	glog.Infof("client %s can download %d bytes from %s\n", client.id, client.dlInfo.availableBits/8, edgeNode.ID)
	totalBytes := client.dlInfo.availableBits / 8
	segments := client.getAvailableSegments(edgeNode)
	segmentsToDownload := make([]string, 0)
	utilInfo := EdgeUtility{nodeId: edgeNode.ID, numUseful: 0, numUseless: 0, bytesUseful: 0}
	for _, seg := range segments {
		_, exists := client.dlInfo.bufferedData[seg]
		if !exists {
			segmentsToDownload = append(segmentsToDownload, seg)
			utilInfo.numUseful += 1
		} else {
			utilInfo.numUseless += 1
		}
	}
	if len(segmentsToDownload) == 0 {
		glog.Infof("No segments available from %s for client %s\n", edgeNode.ID, client.id)
		client.disconnectFromEdgeNode(edgeNode)
	} else {
		bytesDownloaded = client.downloadSegments(edgeNode, segmentsToDownload, totalBytes)
		utilInfo.bytesUseful = bytesDownloaded
	}
	client.stats.edgeUtilities = append(client.stats.edgeUtilities, utilInfo)
	glog.Infof("client %s has %d urls completed, and %d in buffer so far", client.id, len(client.buffer.completedUrls), len(client.dlInfo.bufferedData))

	if len(client.buffer.allUrls) > len(client.buffer.completedUrls) {
		client.stats.contactLogs = append(client.stats.contactLogs, client.dlInfo.tentativeLogs...)
	}
	if bytesDownloaded > 0 {
		client.stats.dlLogs = append(client.stats.dlLogs, client.dlInfo.tentativeLogs...)
		glog.Infof("Client %s has %d dl logs", client.id, len(client.stats.dlLogs))
		client.dlInfo.tentativeLogs = make([]DlLog, 0)
	}
}

/*
This only returns the metadata about segments availabe at the edge node.
*/
func (client *Client) getAvailableSegments(edgeNode *common.EdgeNode) []string {

	//TODO: see how addresses are handled.
	address := edgeNode.ID + ":" + "50056"
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		glog.Errorf("Client %s was unable to connect to %s: %v", client.id, edgeNode.ID, err)
		return nil
	}
	defer conn.Close()

	contentClient := proto.NewEdgeServiceClient(conn)

	segmentRequest := proto.SegmentRequest{
		VideoId:   client.video.videoId,
		ClientId:  client.id,
		SegmentId: "", // empty string means retrieve info about all segments
		StartTime: client.dlInfo.startContact,
		EndTime:   client.dlInfo.endContact,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	segments := make([]string, 0)
	resp, err := contentClient.GetSegment(ctx, &segmentRequest)
	if err != nil {
		glog.Info(err)
	} else {
		if resp.GetStatus() == "node busy" {
			glog.Infof("Client %s was unable to connect to %s because node was busy", client.id, edgeNode.ID)
		} else {
			segments = resp.GetSegments()
			glog.Infof("Client: %s | segments: %d\n", client.id, len(segments))
		}
	}
	return segments
}

/*
This only returns the metadata about segments availabe at the edge node.
*/
func (client *Client) disconnectFromEdgeNode(edgeNode *common.EdgeNode) {

	//TODO: see how addresses are handled.
	address := edgeNode.ID + ":" + "50056"
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		glog.Errorf("Client %s was unable to connect to %s: %v", client.id, edgeNode.ID, err)
		return
	}
	defer conn.Close()

	contentClient := proto.NewEdgeServiceClient(conn)

	segmentRequest := proto.SegmentRequest{
		VideoId:  client.video.videoId,
		ClientId: client.id,
		Remove:   true,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = contentClient.GetSegment(ctx, &segmentRequest)
	if err != nil {
		glog.Info(err)
	}
}

/*
This emulates the download of segments from the edge node to speed up the simulation.
i.e., only makes grpc calls signalling the download.
*/
func (client *Client) downloadSegments(edgeNode *common.EdgeNode, segments []string, bytesAvailable int64) int64 {
	bytesDl := int64(0)
	curSegmentIdx := 0
	for curSegmentIdx < len(segments) {

		curSegment := segments[curSegmentIdx]
		segment, exists := client.video.segments[curSegment]
		if !exists {
			// should never happen.
			panic("client: " + client.id + " | segment: " + curSegment + " not found in video")
		}

		segmentSize := int64(segment.size)
		if segmentSize > bytesAvailable {
			break
		}

		client.downloadSegment(edgeNode, curSegment)

		bytesAvailable -= segmentSize
		client.dlInfo.bufferedData[curSegment] = true
		client.stats.receivedBytesEdge += segmentSize
		bytesDl += segmentSize
		curSegmentIdx += 1
	}
	glog.Infof("Downloaded %d segments from node %s for client %s bytes dl = %d\n", curSegmentIdx, edgeNode.ID, client.id, bytesDl)
	return bytesDl
}

func (client *Client) downloadSegment(edgeNode *common.EdgeNode, segment string) {

	//TODO: see how addresses are handled.
	address := edgeNode.ID + ":" + "50056"
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		glog.Errorf("Client %s was unable to connect to %s: %v", client.id, edgeNode.ID, err)
		return
	}
	defer conn.Close()

	contentClient := proto.NewEdgeServiceClient(conn)

	segmentRequest := proto.SegmentRequest{
		VideoId:   client.video.videoId,
		ClientId:  client.id,
		SegmentId: segment,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := contentClient.GetSegment(ctx, &segmentRequest)
	if err != nil {
		glog.Errorf("Client %s was unable to download segment %s from %s: %v", client.id, segment, edgeNode.ID, err)
	} else {
		//TODO: verify this always reads "Segment Found"
		glog.Infof("Client: %s | status: %s", client.id, resp.GetStatus())
	}
}

/* helper methods */

// TODO: update this based on video input format.
func parseSegmentID(url string) string {
	return url
}

func getDlLogs(client *Client, logs []DlLog) []string {
	loglines := make([]string, 0)
	for _, dlLog := range logs {
		line := fmt.Sprintf("%s,%s,%f,%d", client.id, dlLog.edgeNode, dlLog.timestamp, dlLog.bytes)
		loglines = append(loglines, line)
	}
	return loglines
}
