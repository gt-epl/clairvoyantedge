package clientrunner

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/golang/glog"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
)

type Trajectory struct {
	id     string
	points []common.Point
	curIdx int // this is set to -1 initially as trajectory.Advance() is called at the very beginning reading the first point in trajectory.
}

/*
startTimeOffset is the offset in seconds to add to the timestamp of the trajectory.
This is used to generate poisson or uniform arrivals given all input trajectories start at same time.
*/
func NewTrajectory(filename string, startTimeOffset float64) *Trajectory {
	glog.Infof("Loading trajectory file %s", filename)
	trajectory := Trajectory{id: filename, points: make([]common.Point, 0), curIdx: -1}
	f, err := os.Open(filename)
	if err != nil {
		glog.Fatalf("Failed to open trajectory file %s: %v", filename, err)
	}
	defer f.Close()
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
		// csv row: latitude,longitude,time,velocity
		curlat, err := strconv.ParseFloat(rec[0], 64)
		curlon, err := strconv.ParseFloat(rec[1], 64)
		timestamp, err := strconv.ParseFloat(rec[2], 64)
		speed, err := strconv.ParseFloat(rec[3], 64)
		point := common.Point{Lat: curlat, Lon: curlon, Speed: speed, Timestamp: timestamp + startTimeOffset}
		trajectory.points = append(trajectory.points, point)
	}
	glog.Infof("Got %d points in traj first=%f\n", len(trajectory.points), trajectory.points[0].Timestamp)
	return &trajectory
}

func (trajectory *Trajectory) HasEnded() bool {
	return trajectory.curIdx == len(trajectory.points)
}

func (trajectory *Trajectory) Advance() bool {
	var cur_timestamp float64

	if trajectory.curIdx == -1 {
		// handle the case where the trajectory is just starting.
		cur_timestamp = trajectory.points[0].Timestamp
	} else {
		cur_timestamp = trajectory.points[trajectory.curIdx].Timestamp
	}

	advCtr := 1
	timeMoved := false
	if len(trajectory.points) > trajectory.curIdx+advCtr {
		trajectory.curIdx += advCtr
		if trajectory.points[trajectory.curIdx].Timestamp > cur_timestamp {
			//	glog.Infof("time is now %f point is x=%f, y=%f, curIdx is %d", trajectory.points[trajectory.curIdx].timestamp, trajectory.points[trajectory.curIdx].lon, trajectory.points[trajectory.curIdx].lat, trajectory.curIdx)
			timeMoved = true
		}
	} else {
		trajectory.curIdx = len(trajectory.points)
	}
	return timeMoved
}

func (trajectory *Trajectory) LoadFromFile(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		glog.Fatalf("Failed to open trajectory file %s: %v", filename, err)
	}
	defer f.Close()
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
		// csv row: userid,time,x,y,z,velcoity, we're taking x, y, velocity, time
		curlat, err := strconv.ParseFloat(rec[2], 64)
		curlon, err := strconv.ParseFloat(rec[3], 64)
		speed, err := strconv.ParseFloat(rec[5], 64)
		timestamp, err := strconv.ParseFloat(rec[1], 64)
		point := common.Point{Lat: curlat, Lon: curlon, Speed: speed, Timestamp: timestamp}
		trajectory.points = append(trajectory.points, point)
	}
	glog.Infof("Got %d points in traj first=%f\n", len(trajectory.points), trajectory.points[0].Timestamp)
}
