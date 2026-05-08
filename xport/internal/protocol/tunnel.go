package protocol

import "context"

type TunnelProtocol interface {
	Start(ctx context.Context, opts StartOptions) error
	HandlePayload(connID uint32, payload []byte) error
	Stop() error
}

type StartOptions struct {
	LocalAddr  string
	RemoteAddr string
	ConnID     uint32
	Extra      map[string]interface{}
}

type ProtocolFactory func() TunnelProtocol
