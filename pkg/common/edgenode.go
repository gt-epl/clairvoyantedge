package common

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	sync "sync"
	"time"

	"github.com/golang/glog"
)

type EdgeNode struct {
	ID       string
	Address  string // address is in the format "ip:port"
	Location Point
	Model    []DistBW

	modelMutex          sync.RWMutex // when receiving model updates from edge, cloud needs to lock.
	lastModelUpdateTime int64        // last time the model was updated from the edge.
}

func (edgeNode *EdgeNode) UpdateModel(model []DistBW) {
	edgeNode.modelMutex.Lock()
	defer edgeNode.modelMutex.Unlock()
	edgeNode.Model = make([]DistBW, len(model))
	copy(edgeNode.Model, model)
	edgeNode.lastModelUpdateTime = time.Now().Unix()
}

func (edgeNode *EdgeNode) GetModel() []DistBW {
	edgeNode.modelMutex.RLock()
	defer edgeNode.modelMutex.RUnlock()
	result := make([]DistBW, len(edgeNode.Model))
	copy(result, edgeNode.Model)
	return result
}

type Point struct {
	Lat       float64
	Lon       float64
	Speed     float64
	Timestamp float64
}

/*
Distance-bandwidth network model for each client-edge node pair.
*/
type DistBW struct {
	Distance int
	BW       float64
}

func (edgeNode *EdgeNode) GetDownloadSpeedAtDistance(distance int) float64 {
	i := 0
	j := len(edgeNode.Model) - 1
	if distance < edgeNode.Model[i].Distance {
		return edgeNode.Model[i].BW
	}
	if distance > edgeNode.Model[j].Distance {
		return 0
	}
	var mid int
	for i <= j {
		mid = (i + j) / 2
		if edgeNode.Model[mid].Distance < distance {
			i = mid + 1
		} else if edgeNode.Model[mid].Distance >= distance {
			j = mid - 1
		}
	}
	if i > 1 {
		i -= 1
	}
	return edgeNode.Model[i].BW
}

func GetNearestEdgeNode(nodes []*EdgeNode, point Point) (*EdgeNode, float64) {
	// weird haversine issue, need to switch lat/lon in haversine.go
	pointCoord := Coord{Lat: point.Lon, Lon: point.Lat}

	minDist := math.MaxFloat64
	var minDistNode *EdgeNode

	for _, node := range nodes {
		nodeCoord := Coord{Lat: node.Location.Lon, Lon: node.Location.Lat}
		_, dist := Distance(nodeCoord, pointCoord)
		if dist < minDist {
			minDist = dist
			minDistNode = node
		}
	}
	// haversine returns distance in miles and km. convert km to m
	return minDistNode, minDist * 1000
}

func LoadModel(filename string) []DistBW {
	f, err := os.Open(filename)

	model := make([]DistBW, 0)
	if err != nil {
		fmt.Println(err)
	}
	// model file doesn't seem to have header
	r := csv.NewReader(f)

	for {
		rec, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
		}
		dist, err := strconv.ParseInt(rec[0], 10, 64)
		if err != nil {
			glog.Fatalf("Failed to parse distance: %v", err)
		}
		bw, err := strconv.ParseFloat(rec[1], 64)
		if err != nil {
			glog.Fatalf("Failed to parse bandwidth: %v", err)
		}
		model = append(model, DistBW{Distance: int(dist), BW: bw})
	}
	sort.Slice(model, func(i, j int) bool {
		return model[i].Distance < model[j].Distance
	})
	return model

}

func LoadEdgeNodes(nodeInfoFile string, nodeLocationFile string) []*EdgeNode {
	edgeNodes := make([]*EdgeNode, 0)

	//NOTE: we use a separate location file as rest of the info is static while location changes.
	// read location file
	f, err := os.Open(nodeLocationFile)
	if err != nil {
		glog.Fatalf("Failed to open edge nodes file: %v", err)
	}
	r := csv.NewReader(f)
	_, err = r.Read() // skip header
	if err != nil {
		fmt.Println(err)
	}
	for {
		rec, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
		}
		id := rec[0]
		curlat, err := strconv.ParseFloat(rec[1], 64)
		curlon, err := strconv.ParseFloat(rec[2], 64)

		point := Point{
			Lat: curlat,
			Lon: curlon,
		}

		node := EdgeNode{Location: point, ID: id}

		edgeNodes = append(edgeNodes, &node)
	}
	glog.Infof("location file has %d edge nodes\n", len(edgeNodes))
	f.Close()

	// read info file
	f, err = os.Open(nodeInfoFile)
	if err != nil {
		glog.Fatalf("Failed to open edge nodes file: %v", err)
	}
	r = csv.NewReader(f)
	_, err = r.Read() // skip header
	if err != nil {
		fmt.Println(err)
	}

	for _, node := range edgeNodes {
		rec, err := r.Read()
		if err != nil {
			if err == io.EOF {
				glog.Fatalf("info file has less rows than location file")
				break
			}
		}

		if node.ID != rec[0] {
			glog.Fatalf("id mismatch in info file: %s != %s", node.ID, rec[0])
		}
		node.Address = rec[1]
		node.Model = LoadModel(rec[3])
	}

	return edgeNodes
}
