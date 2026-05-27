package protocol

import "context"

type TunnelProtocol interface {
	Start(ctx context.Context, opts StartOptions) error
	HandlePayload(connID uint32, payload []byte) error
	Stop() error
}

type StartOptions struct {
	LocalAddr   string
	RemoteAddr  string
	ForwardAddr string
	ConnID      uint32
	Extra       map[string]interface{}
	// Callback to write framed payloads back to the tunnel
	WriteFunc func(connID uint32, payload []byte) error
	// Callback to allocate a unique connID from the central resolver
	AssignConnID func() uint32

	// TLS options
	TLSEnabled            bool
	TLSCertFile           string
	TLSKeyFile            string
	TLSInsecureSkipVerify bool
}

type ProtocolFactory func() TunnelProtocol
