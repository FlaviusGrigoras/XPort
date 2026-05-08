package protocol

import (
	"encoding/binary"
	"io"
)

const FrameHeaderSize = 8 // 4B conn ID + 4B payload length

type Frame struct {
	ConnectionID uint32
	PayloadLen   uint32
	Payload      []byte
}

func WriteFrame(w io.Writer, connID uint32, payload []byte) error {
	header := make([]byte, FrameHeaderSize)
	binary.BigEndian.PutUint32(header[0:4], connID)
	binary.BigEndian.PutUint32(header[4:8], uint32(len(payload)))
	if _, err := w.Write(header); err != nil {
		return err
	}
	if _, err := w.Write(payload); err != nil {
		return err
	}
	return nil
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
