package clientrunner

import "github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"

type CurrentDownloadInfo struct {
	availableBits         int64
	startContact          float64
	endContact            float64
	timeOfLastContact     float64
	lastEdgeNodeDistance  float64
	lastConnectedEdgeNode *common.EdgeNode
	bufferedData          map[string]bool
	tentativeLogs         []DlLog
}

type DlStats struct {
	pendingBytes       int
	receivedBytesCloud int
	receivedBytesEdge  int64
	dlLogs             []DlLog
	contactLogs        []DlLog
	edgeUtilities      []EdgeUtility
}

type DlLog struct {
	timestamp float64
	bytes     int64
	edgeNode  string
}

/*
Used to track how useful the Edge is for a client.
*/
type EdgeUtility struct {
	nodeId      string
	numUseful   int64
	numUseless  int64
	bytesUseful int64
}
