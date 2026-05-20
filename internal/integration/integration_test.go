package integration_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/anomalyco/xport/internal/client/tcp"
	"github.com/anomalyco/xport/internal/protocol"
	xportserver "github.com/anomalyco/xport/internal/server"
)

func TestTCPTunnelIntegration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	echoListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echoListener.Close()

	go func() {
		for {
			conn, err := echoListener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				io.Copy(conn, conn)
			}(conn)
		}
	}()
	echoAddr := echoListener.Addr().String()
	t.Logf("Echo service on %s", echoAddr)

	pool := xportserver.NewPortPool(8000, 8009)
	handshakeServer := xportserver.NewHandshakeServer(pool)
	if err := handshakeServer.Start("127.0.0.1:9100"); err != nil {
		t.Fatalf("handshake server: %v", err)
	}
	defer handshakeServer.Stop()
	t.Logf("Handshake server on :9100")

	client := &tcp.Client{}
	if err := client.Connect("127.0.0.1:9100"); err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer client.Stop()

	assignedPort := client.AssignedPort()
	t.Logf("Client assigned port %d", assignedPort)

	client.SetLocalService(echoAddr)
	if err := client.Start(ctx); err != nil {
		t.Fatalf("client start: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	var publicConn net.Conn
	for i := 0; i < 5; i++ {
		publicConn, err = net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", assignedPort), 500*time.Millisecond)
		if err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial public port: %v", err)
	}
	defer publicConn.Close()

	testData := []byte("hello tunnel")
	if _, err := publicConn.Write(testData); err != nil {
		t.Fatalf("write to public: %v", err)
	}

	buf := make([]byte, 1024)
	publicConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, err := publicConn.Read(buf)
	if err != nil {
		t.Fatalf("read from public: %v", err)
	}

	if string(buf[:n]) != string(testData) {
		t.Errorf("expected %q, got %q", testData, buf[:n])
	}
	t.Logf("Successfully tunneled data through port %d", assignedPort)
}

func TestFraming(t *testing.T) {
	frame := &protocol.Frame{
		ConnectionID: 123,
		PayloadLen:   5,
		Payload:      []byte("hello"),
	}

	buf := &strings.Builder{}
	err := protocol.WriteFrame(buf, frame.ConnectionID, frame.Payload)
	if err != nil {
		t.Fatal(err)
	}

	readFrame, err := protocol.ReadFrame(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}

	if readFrame.ConnectionID != frame.ConnectionID {
		t.Errorf("connID: expected %d, got %d", frame.ConnectionID, readFrame.ConnectionID)
	}
	if string(readFrame.Payload) != string(frame.Payload) {
		t.Errorf("payload: expected %q, got %q", frame.Payload, readFrame.Payload)
	}
}
