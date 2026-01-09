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

	updateChannel chan float64
}

func NewClockService() *ClockService {
	return &ClockService{currentTime: 0}
}

func (s *ClockService) UpdateClock(ctx context.Context, req *proto.ClockUpdateRequest) (*proto.ClockUpdateReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	oldTime := s.currentTime
	s.currentTime = req.GetNewClock()
	s.updateChannel <- s.currentTime

	return &proto.ClockUpdateReply{OldClock: oldTime}, nil
}

// GetCurrentTime returns the current clock time.
func (s *ClockService) GetCurrentTime() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.currentTime
}

func (s *ClockService) GetUpdateChannel() chan float64 {
	return s.updateChannel
}
