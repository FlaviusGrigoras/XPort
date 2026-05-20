package protocol

import (
	"encoding/binary"
	"io"
	"sync"
)

const FrameHeaderSize = 8 // 4B conn ID + 4B payload length

type Frame struct {
	ConnectionID uint32
	PayloadLen   uint32
	Payload      []byte
}

type TunnelWriter struct {
	w  io.Writer
	mu sync.Mutex
}

func NewTunnelWriter(w io.Writer) *TunnelWriter {
	return &TunnelWriter{w: w}
}

func (t *TunnelWriter) WriteFrame(connID uint32, payload []byte) error {
	frame := make([]byte, FrameHeaderSize+len(payload))
	binary.BigEndian.PutUint32(frame[0:4], connID)
	binary.BigEndian.PutUint32(frame[4:8], uint32(len(payload)))
	copy(frame[8:], payload)

	t.mu.Lock()
	defer t.mu.Unlock()
	_, err := t.w.Write(frame)
	return err
}

func ReadFrame(r io.Reader) (*Frame, error) {
	header := make([]byte, FrameHeaderSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}
	connID := binary.BigEndian.Uint32(header[0:4])
	payloadLen := binary.BigEndian.Uint32(header[4:8])
	payload := make([]byte, payloadLen)
	if payloadLen > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, err
		}
	}
	return &Frame{
		ConnectionID: connID,
		PayloadLen:   payloadLen,
		Payload:      payload,
	}, nil
}
