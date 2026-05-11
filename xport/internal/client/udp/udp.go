package udp

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"time"

	"github.com/anomalyco/xport/internal/protocol"
	udpproto "github.com/anomalyco/xport/internal/protocol/udp"
)

type Client struct {
	conn         net.Conn
	serverAddr   string
	localAddr    string
	assignedPort int
	protoHandler *udpproto.UDPProtocol
}

func (c *Client) Connect(serverAddr string) error {
	conn, err := net.DialTimeout("tcp", serverAddr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("connect to server: %w", err)
	}
	c.conn = conn
	fmt.Printf("[client] Connected to %s, c.conn=%v\n", serverAddr, conn)

	// Send protocol identifier (2 = UDP)
	if err := binary.Write(c.conn, binary.BigEndian, uint8(2)); err != nil {
		conn.Close()
		return fmt.Errorf("write handshake: %w", err)
	}

	var port uint16
	fmt.Println("[client] Waiting for handshake...")
	if err := binary.Read(c.conn, binary.BigEndian, &port); err != nil {
		fmt.Printf("[client] Handshake read error: %v\n", err)
		conn.Close()
		return fmt.Errorf("read handshake: %w", err)
	}
	fmt.Printf("[client] Received port: %d\n", port)

	if port == 0 {
		conn.Close()
		return fmt.Errorf("server has no available ports")
	}

	c.assignedPort = int(port)
	fmt.Printf("Connected to %s:%d (UDP)\n", serverAddr, port)
	return nil
}

func (c *Client) SetLocalService(addr string) {
	c.localAddr = addr
}

func (c *Client) Start(ctx context.Context) error {
	c.protoHandler = udpproto.NewUDPProtocol()
	
	opts := protocol.StartOptions{
		ForwardAddr: c.localAddr,
		WriteFunc: func(connID uint32, payload []byte) error {
			return protocol.WriteFrame(c.conn, connID, payload)
		},
	}
	
	if err := c.protoHandler.Start(ctx, opts); err != nil {
		return fmt.Errorf("start udp protocol: %w", err)
	}
	
	go c.readLoop(ctx)
	return nil
}

func (c *Client) readLoop(ctx context.Context) {
	fmt.Println("[client] UDP readLoop started")
	for {
		select {
		case <-ctx.Done():
			fmt.Println("[client] readLoop: context done")
			return
		default:
		}

		frame, err := protocol.ReadFrame(c.conn)
		if err != nil {
			fmt.Printf("[client] readLoop error: %v\n", err)
			return
		}

		if frame.ConnectionID == 0 {
			continue
		}

		if len(frame.Payload) > 0 {
			c.protoHandler.HandlePayload(frame.ConnectionID, frame.Payload)
		}
	}
}

func (c *Client) AssignedPort() int {
	return c.assignedPort
}

func (c *Client) Stop() error {
	if c.protoHandler != nil {
		c.protoHandler.Stop()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
