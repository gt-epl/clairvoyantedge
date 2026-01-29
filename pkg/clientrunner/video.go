package clientrunner

type Segment struct {
	id   string
	size float64
}

type Video struct {
	segments map[string]Segment
	videoId  string
}

func NewVideo(videoId string) Video {
	return Video{segments: make(map[string]Segment), videoId: videoId}
}
