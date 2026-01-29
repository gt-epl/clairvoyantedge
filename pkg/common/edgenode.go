package common

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path"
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
	pointCoord := Coord{Lat: point.Lat, Lon: point.Lon}

	minDist := math.MaxFloat64
	var minDistNode *EdgeNode

	for _, node := range nodes {
		nodeCoord := Coord{Lat: node.Location.Lat, Lon: node.Location.Lon}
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

// LoadEdgeNodes loads edge nodes from a single CSV file.
// Expected CSV format: name,address,model,latitude,longitude
func LoadEdgeNodes(nodeFile string, modelPath string) []*EdgeNode {
	edgeNodes := make([]*EdgeNode, 0)

	f, err := os.Open(nodeFile)
	if err != nil {
		glog.Fatalf("Failed to open edge nodes file: %v", err)
	}
	defer f.Close()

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
		address := rec[1]
		modelFile := path.Join(modelPath, rec[2])

		lat, err := strconv.ParseFloat(rec[3], 64)
		if err != nil {
			glog.Fatalf("Failed to parse latitude for node %s: %v", id, err)
		}
		lon, err := strconv.ParseFloat(rec[4], 64)
		if err != nil {
			glog.Fatalf("Failed to parse longitude for node %s: %v", id, err)
		}

		node := &EdgeNode{
			ID:       id,
			Address:  address,
			Location: Point{Lat: lat, Lon: lon},
			Model:    LoadModel(modelFile),
		}

		edgeNodes = append(edgeNodes, node)
	}

	glog.Infof("Loaded %d edge nodes from %s\n", len(edgeNodes), nodeFile)
	return edgeNodes
}
