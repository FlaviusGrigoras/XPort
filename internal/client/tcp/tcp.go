package tcp

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/anomalyco/xport/internal/protocol"
)

type Client struct {
	conn         net.Conn
	serverAddr   string
	localAddr    string
	assignedPort int
	tunnels      map[uint32]net.Conn
	mu           sync.Mutex
	tunnelWriter *protocol.TunnelWriter
}

func (c *Client) Connect(serverAddr string) error {
	conn, err := net.DialTimeout("tcp", serverAddr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("connect to server: %w", err)
	}
	c.conn = conn
	c.tunnelWriter = protocol.NewTunnelWriter(conn)

	// Send protocol identifier (1 = TCP)
	if err := binary.Write(c.conn, binary.BigEndian, uint8(1)); err != nil {
		conn.Close()
		return fmt.Errorf("write handshake: %w", err)
	}

	var port uint16
	if err := binary.Read(c.conn, binary.BigEndian, &port); err != nil {
		conn.Close()
		return fmt.Errorf("read handshake: %w", err)
	}

	if port == 0 {
		conn.Close()
		return fmt.Errorf("server has no available ports")
	}

	c.assignedPort = int(port)
	return nil
}

func (c *Client) SetLocalService(addr string) {
	c.localAddr = addr
}

func (c *Client) Start(ctx context.Context) error {
	c.tunnels = make(map[uint32]net.Conn)
	go c.readLoop(ctx)
	return nil
}

func (c *Client) readLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		frame, err := protocol.ReadFrame(c.conn)
		if err != nil {
			return
		}

		if frame.ConnectionID == 0 {
			continue
		}

		c.mu.Lock()
		localConn, ok := c.tunnels[frame.ConnectionID]
		c.mu.Unlock()

		if !ok {
			go c.handleNewConnection(frame.ConnectionID, frame.Payload)
		} else if len(frame.Payload) > 0 {
			localConn.Write(frame.Payload)
		}
	}
}

func (c *Client) handleNewConnection(connID uint32, initialPayload []byte) {
	localConn, err := net.DialTimeout("tcp", c.localAddr, 5*time.Second)
	if err != nil {
		return
	}

	c.mu.Lock()
	c.tunnels[connID] = localConn
	c.mu.Unlock()

	defer func() {
		localConn.Close()
		c.mu.Lock()
		delete(c.tunnels, connID)
		c.mu.Unlock()
	}()

	// Write initial payload before entering read loop
	if len(initialPayload) > 0 {
		localConn.Write(initialPayload)
	}

	buf := make([]byte, 4096)
	for {
		n, err := localConn.Read(buf)
		if err != nil {
			return
		}
		if n > 0 {
			c.tunnelWriter.WriteFrame(connID, buf[:n])
		}
	}
}

func (c *Client) AssignedPort() int {
	return c.assignedPort
}

func (c *Client) Stop() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
