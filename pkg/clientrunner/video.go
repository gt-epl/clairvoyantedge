package clientrunner

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

type Segment struct {
	id   string
	size float64
}

type Video struct {
	segments map[string]Segment
	videoId  string
}

func ParseVideo(filename string, videoId string) Video {
	totalSize := 0.0
	f, err := os.Open(filename)
	segments := make(map[string]Segment)
	if err != nil {
		fmt.Println(err)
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
		vsize, err := strconv.ParseFloat(rec[1], 64)
		segment := Segment{id: videoId + "_" + rec[0], size: vsize}
		segments[videoId+"_"+rec[0]] = segment
		totalSize += vsize
	}
	return Video{segments: segments, videoId: videoId}
}
