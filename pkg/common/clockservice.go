package common

import (
	"context"
	"sync"

	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
)

// ClockService implements the ClockServerServer interface for cloud and edge nodes.
type ClockService struct {
	proto.UnimplementedClockServiceServer
	mu          sync.Mutex
	currentTime float64

	updateChannels []chan float64
	updateChMu     sync.Mutex
}

func NewClockService() *ClockService {
	return &ClockService{currentTime: 0, updateChannels: make([]chan float64, 0)}
}

func (s *ClockService) UpdateClock(ctx context.Context, req *proto.ClockUpdateRequest) (*proto.ClockUpdateReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	oldTime := s.currentTime
	s.currentTime = req.GetNewClock()
	for _, channel := range s.updateChannels {
		select {
		case channel <- s.currentTime:
		default:
			// channel is not ready to receive, skip
		}
	}

	return &proto.ClockUpdateReply{OldClock: oldTime}, nil
}

// GetCurrentTime returns the current clock time.
func (s *ClockService) GetCurrentTime() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.currentTime
}

func (s *ClockService) GetUpdateChannel() chan float64 {
	s.updateChMu.Lock()
	defer s.updateChMu.Unlock()
	newChannel := make(chan float64)
	s.updateChannels = append(s.updateChannels, newChannel)
	return newChannel
}
