package server

import (
	"fmt"
	"sync"
)

type PortPool struct {
	mu    sync.Mutex
	ports map[int]bool // true = available
	min   int
	max   int
}

func NewPortPool(min, max int) *PortPool {
	p := &PortPool{
		ports: make(map[int]bool),
		min:   min,
		max:   max,
	}
	for i := min; i <= max; i++ {
		p.ports[i] = true
	}
	return p
}

func (p *PortPool) Acquire() (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for port, available := range p.ports {
		if available {
			p.ports[port] = false
			return port, nil
		}
	}
	return 0, fmt.Errorf("no available ports in pool %d-%d", p.min, p.max)
}

func (p *PortPool) Release(port int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if port >= p.min && port <= p.max {
		p.ports[port] = true
	}
}
