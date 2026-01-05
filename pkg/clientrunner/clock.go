/*
The clock is used to synchronize the clocks of the nodes (cloud and edge) in the network in the distributed simulation.
The clock is advanced by the simulation runner.
*/
package clientrunner

type Clock struct {
	currentTime int64
	increment   int64
}

func NewClock() *Clock {
	return &Clock{currentTime: 0, increment: 1}
}

func (c *Clock) AdvanceTime() int64 {
	c.currentTime += c.increment
	return c.currentTime
}
