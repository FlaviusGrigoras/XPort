package server

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/anomalyco/xport/internal/protocol"
)

type HandshakeServer struct {
	listener net.Listener
	pool     *PortPool
	mu       sync.Mutex
	active   map[int]*clientSession
	ctx      chan struct{}
}

type clientSession struct {
	conn net.Conn
	pub  *PublicServer
}

func NewHandshakeServer(pool *PortPool) *HandshakeServer {
	return &HandshakeServer{
		pool:   pool,
		active: make(map[int]*clientSession),
		ctx:    make(chan struct{}),
	}
}

func (h *HandshakeServer) Start(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("handshake: %w", err)
	}
	h.listener = ln
	go h.acceptLoop()
	return nil
}

func (h *HandshakeServer) acceptLoop() {
	for {
		select {
		case <-h.ctx:
			return
		default:
		}

		conn, err := h.listener.Accept()
		if err != nil {
			select {
			case <-h.ctx:
				return
			default:
				continue
			}
		}
		go h.handleClient(conn)
	}
}

func (h *HandshakeServer) handleClient(conn net.Conn) {
	clientAddr := strings.Split(conn.RemoteAddr().String(), ":")[0]

	port, err := h.pool.Acquire()
	if err != nil {
		binary.Write(conn, binary.BigEndian, uint16(0))
		conn.Close()
		fmt.Printf("Client %s failed: %s\n", clientAddr, err.Error())
		return
	}

	pub := NewPublicServer(port, conn)

	if err := pub.Start(); err != nil {
		h.pool.Release(port)
		conn.Close()
		return
	}

	h.mu.Lock()
	h.active[port] = &clientSession{conn: conn, pub: pub}
	h.mu.Unlock()

	if err := binary.Write(conn, binary.BigEndian, uint16(port)); err != nil {
		h.pool.Release(port)
		pub.Stop()
		conn.Close()
		return
	}

	fmt.Printf("[server] Connected to %s, forwarded port %d\n", clientAddr, port)
	fmt.Printf("[server] Starting readLoop for conn %v\n", conn)

	h.readLoop(conn, pub, port)
}

func (h *HandshakeServer) readLoop(conn net.Conn, pub *PublicServer, port int) {
	defer func() {
		pub.Stop()
		h.pool.Release(port)
		h.mu.Lock()
		delete(h.active, port)
		h.mu.Unlock()
		conn.Close()
		fmt.Printf("Client disconnected, port %d released\n", port)
	}()

	for {
		frame, err := protocol.ReadFrame(conn)
		if err != nil {
			fmt.Printf("[server] readLoop error: %v\n", err)
			return
		}
		fmt.Printf("[server] received frame: connID=%d, payloadLen=%d\n", frame.ConnectionID, len(frame.Payload))
		if len(frame.Payload) > 0 {
			pub.SendToPublic(frame.ConnectionID, frame.Payload)
		}
	}
}

func (h *HandshakeServer) Stop() {
	close(h.ctx)
	if h.listener != nil {
		h.listener.Close()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for port, session := range h.active {
		session.pub.Stop()
		h.pool.Release(port)
		session.conn.Close()
		delete(h.active, port)
	}
}
