package tcp

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"

	"github.com/anomalyco/xport/internal/protocol"
)

type Server struct {
	localAddr   string
	forwardAddr string
	listener    net.Listener
	tunnels     map[uint32]net.Conn
}

func (s *Server) Start(ctx context.Context, opts protocol.StartOptions) error {
	s.localAddr = opts.LocalAddr
	s.forwardAddr = opts.ForwardAddr
	s.tunnels = make(map[uint32]net.Conn)

	var ln net.Listener
	var err error

	if opts.TLSEnabled {
		cert, err := tls.LoadX509KeyPair(opts.TLSCertFile, opts.TLSKeyFile)
		if err != nil {
			return fmt.Errorf("failed to load TLS cert: %w", err)
		}
		tlsConfig := &tls.Config{
			Certificates: []tls.Certificate{cert},
		}
		ln, err = tls.Listen("tcp", s.localAddr, tlsConfig)
	} else {
		ln, err = net.Listen("tcp", s.localAddr)
	}
	if err != nil {
		return err
	}
	s.listener = ln

	go s.acceptLoop(ctx)
	return nil
}

func (s *Server) acceptLoop(ctx context.Context) {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	for {
		frame, err := protocol.ReadFrame(conn)
		if err != nil {
			return
		}

		if existingConn, ok := s.tunnels[frame.ConnectionID]; ok {
			if len(frame.Payload) > 0 {
				existingConn.Write(frame.Payload)
			}
		} else {
			go s.createTunnel(frame.ConnectionID, frame.Payload, conn)
		}
	}
}

func (s *Server) createTunnel(connID uint32, initialPayload []byte, clientConn net.Conn) {
	localConn, err := net.Dial("tcp", s.forwardAddr)
	if err != nil {
		return
	}

	s.tunnels[connID] = localConn

	if len(initialPayload) > 0 {
		localConn.Write(initialPayload)
	}

	buf := make([]byte, 4096)
	for {
		n, err := localConn.Read(buf)
		if err != nil {
			delete(s.tunnels, connID)
			return
		}
		if n > 0 {
			protocol.WriteFrame(clientConn, connID, buf[:n])
		}
	}
}

func (s *Server) HandlePayload(connID uint32, payload []byte) error {
	conn, ok := s.tunnels[connID]
	if !ok {
		return fmt.Errorf("tunnel %d not found", connID)
	}
	_, err := conn.Write(payload)
	return err
}

func (s *Server) Addr() net.Addr {
	if s.listener != nil {
		return s.listener.Addr()
	}
	return nil
}

func (s *Server) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}
