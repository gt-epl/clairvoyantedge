/*
The clock is used to synchronize the clocks of the nodes (cloud and edge) in the network in the distributed simulation.
The clock is advanced by the simulation runner.
*/
package clientrunner

import (
	"context"
	"log"

	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clock struct {
	currentTime float64
	increment   float64
	nodeAddrs   []string
	clients     []proto.ClockServiceClient
}

func NewClock(nodeAddrs []string) *Clock {
	connectedAddrs := make([]string, 0, len(nodeAddrs))
	clients := make([]proto.ClockServiceClient, 0, len(nodeAddrs))

	for _, addr := range nodeAddrs {
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("Failed to connect to node %s: %v", addr, err)
			continue
		}
		connectedAddrs = append(connectedAddrs, addr)
		clients = append(clients, proto.NewClockServiceClient(conn))
	}

	return &Clock{
		currentTime: 0,
		increment:   1,
		nodeAddrs:   connectedAddrs,
		clients:     clients,
	}
}

func (c *Clock) AdvanceTime() float64 {
	c.currentTime += c.increment

	// Update clock on all nodes (edge and cloud)
	for i, client := range c.clients {
		_, err := client.UpdateClock(context.Background(), &proto.ClockUpdateRequest{
			NewClock: c.currentTime,
		})
		if err != nil {
			log.Printf("Failed to update clock on node %s: %v", c.nodeAddrs[i], err)
		}
	}

	return c.currentTime
}
