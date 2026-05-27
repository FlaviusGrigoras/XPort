package server

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/anomalyco/xport/internal/protocol"
	udpproto "github.com/anomalyco/xport/internal/protocol/udp"
)

type HandshakeServer struct {
	listener net.Listener
	pool     *PortPool
	mu       sync.Mutex
	active   map[int]*clientSession
	ctx      chan struct{}
}

type clientSession struct {
	conn     net.Conn
	handler  ProtocolHandler
	resolver *UnifiedResolver
	stopper  func()
	proto    string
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
	log.Printf("[+] New connection received from %s", conn.RemoteAddr().String())
	clientAddr := strings.Split(conn.RemoteAddr().String(), ":")[0]

	var protoType uint8
	if err := binary.Read(conn, binary.BigEndian, &protoType); err != nil {
		conn.Close()
		return
	}

	port, err := h.pool.Acquire()
	if err != nil {
		binary.Write(conn, binary.BigEndian, uint16(0))
		conn.Close()
		fmt.Printf("Client %s failed: %s\n", clientAddr, err.Error())
		return
	}

	resolver := NewUnifiedResolver()
	tunnelWriter := protocol.NewTunnelWriter(conn)
	var handler ProtocolHandler
	var stopper func()
	var protoStr string

	if protoType == 1 { // TCP
		protoStr = "TCP"
		pub := NewPublicServer(port, conn, resolver, tunnelWriter)
		if err := pub.Start(); err != nil {
			resolver.Stop()
			h.pool.Release(port)
			conn.Close()
			return
		}
		handler = pub
		stopper = pub.Stop
	} else if protoType == 2 { // UDP
		protoStr = "UDP"
		udpHandler := udpproto.NewUDPProtocol()
		opts := protocol.StartOptions{
			LocalAddr: fmt.Sprintf("0.0.0.0:%d", port),
			WriteFunc: func(connID uint32, payload []byte) error {
				return tunnelWriter.WriteFrame(connID, payload)
			},
			AssignConnID: func() uint32 {
				return resolver.GenerateID()
			},
		}
		if err := udpHandler.Start(context.Background(), opts); err != nil {
			resolver.Stop()
			h.pool.Release(port)
			conn.Close()
			return
		}
		handler = udpHandler
		stopper = func() { udpHandler.Stop() }
	} else {
		// Unknown protocol
		binary.Write(conn, binary.BigEndian, uint16(0))
		resolver.Stop()
		h.pool.Release(port)
		conn.Close()
		return
	}

	h.mu.Lock()
	h.active[port] = &clientSession{conn: conn, handler: handler, resolver: resolver, stopper: stopper, proto: protoStr}
	h.mu.Unlock()
	h.dumpStatus()

	if err := binary.Write(conn, binary.BigEndian, uint16(port)); err != nil {
		h.pool.Release(port)
		stopper()
		resolver.Stop()
		conn.Close()
		return
	}

	log.Printf("[✔] Tunnel established: %s <-> :%d (%s)", clientAddr, port, protoStr)

	h.readLoop(conn, stopper, resolver, port)
}

func (h *HandshakeServer) readLoop(conn net.Conn, stopper func(), resolver *UnifiedResolver, port int) {
	defer func() {
		stopper()
		resolver.Stop()
		h.pool.Release(port)
		h.mu.Lock()
		delete(h.active, port)
		h.mu.Unlock()
		h.dumpStatus()
		conn.Close()
		log.Printf("[-] Tunnel closed: %s <-> :%d", conn.RemoteAddr().String(), port)
	}()

	for {
		frame, err := protocol.ReadFrame(conn)
		if err != nil {
			return
		}
		if len(frame.Payload) > 0 {
			_ = resolver.RoutePayload(frame.ConnectionID, frame.Payload)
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
		session.stopper()
		session.resolver.Stop()
		h.pool.Release(port)
		session.conn.Close()
		delete(h.active, port)
	}
	os.Remove("/tmp/xport.status")
}

func (h *HandshakeServer) dumpStatus() {
	var sb strings.Builder
	h.mu.Lock()
	defer h.mu.Unlock()
	for port, session := range h.active {
		sb.WriteString(fmt.Sprintf("Port: %d, Protocol: %s, Remote: %s\n", port, session.proto, session.conn.RemoteAddr().String()))
	}
	os.WriteFile("/tmp/xport.status", []byte(sb.String()), 0644)
}
