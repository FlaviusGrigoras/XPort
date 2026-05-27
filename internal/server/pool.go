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

// UnifiedResolver routes payloads based on connID protocol mapping.
// It implements thread-safe state tracking using chan idMap.
type UnifiedResolver struct {
	stateChan chan func(*resolverState)
}

// ProtocolHandler is an interface that wraps the HandlePayload method.
// Both internal/server/public.go and internal/protocol/udp/udp.go can implement this.
type ProtocolHandler interface {
	HandlePayload(connID uint32, payload []byte) error
}

type resolverState struct {
	idMap  map[uint32]ProtocolHandler
	nextID uint32
}

func NewUnifiedResolver() *UnifiedResolver {
	r := &UnifiedResolver{
		stateChan: make(chan func(*resolverState), 100),
	}
	go r.run()
	return r
}

func (r *UnifiedResolver) run() {
	state := &resolverState{
		idMap:  make(map[uint32]ProtocolHandler),
		nextID: 1,
	}
	for op := range r.stateChan {
		op(state)
	}
}

func (r *UnifiedResolver) GenerateID() uint32 {
	replyChan := make(chan uint32, 1)
	r.stateChan <- func(state *resolverState) {
		id := state.nextID
		state.nextID++
		replyChan <- id
	}
	return <-replyChan
}

func (r *UnifiedResolver) Register(connID uint32, handler ProtocolHandler) {
	r.stateChan <- func(state *resolverState) {
		state.idMap[connID] = handler
	}
}

func (r *UnifiedResolver) Unregister(connID uint32) {
	r.stateChan <- func(state *resolverState) {
		delete(state.idMap, connID)
	}
}

func (r *UnifiedResolver) RoutePayload(connID uint32, payload []byte) error {
	replyChan := make(chan ProtocolHandler, 1)
	r.stateChan <- func(state *resolverState) {
		replyChan <- state.idMap[connID]
	}

	handler := <-replyChan
	if handler == nil {
		return fmt.Errorf("no protocol registered for connID %d", connID)
	}

	return handler.HandlePayload(connID, payload)
}

func (r *UnifiedResolver) Stop() {
	close(r.stateChan)
}
