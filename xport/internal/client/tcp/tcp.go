package tcp

import (
	"context"
	"net"
	"time"

	"github.com/anomalyco/xport/internal/protocol"
)

type Client struct {
	conn   net.Conn
	remote string
}

func (c *Client) Start(ctx context.Context, opts protocol.StartOptions) error {
	conn, err := net.Dial("tcp", opts.RemoteAddr)
	if err != nil {
		return err
	}
	c.conn = conn
	c.remote = opts.RemoteAddr
	return nil
}

func (c *Client) HandlePayload(connID uint32, payload []byte) error {
	return protocol.WriteFrame(c.conn, connID, payload)
}

func (c *Client) ReadFrame() (*protocol.Frame, error) {
	return protocol.ReadFrame(c.conn)
}

func (c *Client) Stop() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

type Server struct {
	localAddr string
	remote    string
	conn      net.Conn
}

func (s *Server) Start(ctx context.Context, opts protocol.StartOptions) error {
	s.localAddr = opts.LocalAddr
	s.remote = opts.RemoteAddr

	ln, err := net.Listen("tcp", s.localAddr)
	if err != nil {
		return err
	}

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					continue
				}
			}
			go s.handleLocalConnection(conn)
		}
	}()

	return nil
}

func (s *Server) handleLocalConnection(conn net.Conn) {
	defer conn.Close()

	remoteConn, err := net.Dial("tcp", s.remote)
	if err != nil {
		return
	}
	defer remoteConn.Close()

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			if n > 0 {
				connID := uint32(time.Now().UnixNano())
				protocol.WriteFrame(remoteConn, connID, buf[:n])
			}
		}
	}()

	buf := make([]byte, 4096)
	for {
		n, err := remoteConn.Read(buf)
		if err != nil {
			return
		}
		if n > 0 {
			conn.Write(buf[:n])
		}
	}
}

func (s *Server) HandlePayload(connID uint32, payload []byte) error {
	return nil
}

func (s *Server) Stop() error {
	return nil
}
