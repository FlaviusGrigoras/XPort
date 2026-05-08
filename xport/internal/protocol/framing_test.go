package protocol

import (
	"bytes"
	"testing"
)

func TestWriteAndReadFrame(t *testing.T) {
	var buf bytes.Buffer
	connID := uint32(12345)
	payload := []byte("hello world")

	err := WriteFrame(&buf, connID, payload)
	if err != nil {
		t.Fatalf("WriteFrame failed: %v", err)
	}

	frame, err := ReadFrame(&buf)
	if err != nil {
		t.Fatalf("ReadFrame failed: %v", err)
	}

	if frame.ConnectionID != connID {
		t.Errorf("expected connID %d, got %d", connID, frame.ConnectionID)
	}

	if frame.PayloadLen != uint32(len(payload)) {
		t.Errorf("expected payload len %d, got %d", len(payload), frame.PayloadLen)
	}

	if string(frame.Payload) != string(payload) {
		t.Errorf("expected payload %s, got %s", payload, frame.Payload)
	}
}
