package clientrunner

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"

	"github.com/golang/glog"
)

type EdgeNode struct {
	id       string
	ip       string
	location Point
	model    []DistBW
}

type Point struct {
	lat       float64
	lon       float64
	speed     float64
	timestamp float64
}

/*
Distance-bandwidth network model for each client-edge node pair.
*/
type DistBW struct {
	distance int
	bw       float64
}

func (edgeNode *EdgeNode) GetDownloadSpeedAtDistance(distance int) float64 {
	i := 0
	j := len(edgeNode.model) - 1
	if distance < edgeNode.model[i].distance {
		return edgeNode.model[i].bw
	}
	if distance > edgeNode.model[j].distance {
		return 0
	}
	var mid int
	for i <= j {
		mid = (i + j) / 2
		if edgeNode.model[mid].distance < distance {
			i = mid + 1
		} else if edgeNode.model[mid].distance >= distance {
			j = mid - 1
		}
	}
	if i > 1 {
		i -= 1
	}
	return edgeNode.model[i].bw
}

func getCoord(p Point) Coord {
	return Coord{Lat: p.lon, Lon: p.lat}
}

func GetNearestEdgeNode(nodes []*EdgeNode, point Point) (*EdgeNode, float64) {
	// weird haversine issue, need to switch lat/lon in haversine.go
	pointCoord := Coord{Lat: point.lon, Lon: point.lat}

	minDist := math.MaxFloat64
	minDistNode := nodes[0]

	for _, node := range nodes {
		nodeCoord := Coord{Lat: node.location.lon, Lon: node.location.lat}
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
		speed, err := strconv.ParseFloat(rec[1], 64)
		model = append(model, DistBW{distance: int(dist), bw: speed})
	}
	sort.Slice(model, func(i, j int) bool {
		return model[i].distance < model[j].distance
	})
	return model

}

func LoadEdgeNodes(filename string) []*EdgeNode {
	edgeNodes := make([]*EdgeNode, 0)

	f, err := os.Open(filename)
	if err != nil {
		glog.Fatalf("Failed to open edge nodes file: %v", err)
	}
	r := csv.NewReader(f)
	_, err = r.Read()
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
		curlat, err := strconv.ParseFloat(rec[0], 64)
		curlon, err := strconv.ParseFloat(rec[1], 64)

		point := Point{lat: curlat, lon: curlon}
		modelPath := rec[4]

		node := EdgeNode{location: point, id: rec[2], ip: rec[3], model: LoadModel(modelPath)}

		edgeNodes = append(edgeNodes, &node)
	}
	glog.Infof("Got %d edge nodes\n", len(edgeNodes))
	return edgeNodes
}
