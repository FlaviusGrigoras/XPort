package server

import (
	"fmt"
	"net"
	"sync"

	"github.com/anomalyco/xport/internal/protocol"
)

type PublicServer struct {
	port     int
	tunnel   net.Conn
	ln       net.Listener
	conns    map[uint32]net.Conn
	mu       sync.Mutex
	resolver *UnifiedResolver
}

func NewPublicServer(port int, tunnel net.Conn, resolver *UnifiedResolver) *PublicServer {
	return &PublicServer{
		port:     port,
		tunnel:   tunnel,
		conns:    make(map[uint32]net.Conn),
		resolver: resolver,
	}
}

func (p *PublicServer) Start() error {
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", p.port))
	if err != nil {
		return err
	}
	p.ln = ln

	go p.acceptLoop()
	return nil
}

func (p *PublicServer) acceptLoop() {
	for {
		conn, err := p.ln.Accept()
		if err != nil {
			return
		}
		connID := p.resolver.GenerateID()
		p.resolver.Register(connID, p)

		p.mu.Lock()
		p.conns[connID] = conn
		p.mu.Unlock()

		go p.handlePublic(conn, connID)
	}
}

func (p *PublicServer) handlePublic(conn net.Conn, connID uint32) {
	defer func() {
		conn.Close()
		p.resolver.Unregister(connID)
		p.mu.Lock()
		delete(p.conns, connID)
		p.mu.Unlock()
	}()

	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Printf("[public] read error on conn %d: %v\n", connID, err)
			return
		}
		if n > 0 {
			fmt.Printf("[public] received %d bytes from public, sending to tunnel (connID=%d)\n", n, connID)
			protocol.WriteFrame(p.tunnel, connID, buf[:n])
		}
	}
}

func (p *PublicServer) HandlePayload(connID uint32, payload []byte) error {
	p.mu.Lock()
	conn, ok := p.conns[connID]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("public connection %d not found", connID)
	}
	_, err := conn.Write(payload)
	return err
}

func (p *PublicServer) Stop() {
	if p.ln != nil {
		p.ln.Close()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, conn := range p.conns {
		conn.Close()
	}
}
