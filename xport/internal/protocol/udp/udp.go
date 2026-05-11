package udp

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"net"
	"sync"
	"time"

	"github.com/anomalyco/xport/internal/protocol"
)

const (
	MaxUDPPayloadSize = 1472
	IdleTimeout       = 30 * time.Second
)

type idMap struct {
	addrToConnID map[string]uint32
	connIDToAddr map[uint32]*net.UDPAddr

	// TimerWheel state
	slots       [][]uint32
	currentSlot int
	connPos     map[uint32]int // connID -> slot index
}

func refreshTimer(state *idMap, connID uint32) {
	ticks := int(IdleTimeout / time.Second)
	if ticks < 1 {
		ticks = 1
	}
	targetSlot := (state.currentSlot + ticks) % len(state.slots)
	state.slots[targetSlot] = append(state.slots[targetSlot], connID)
	state.connPos[connID] = targetSlot
}

type UDPProtocol struct {
	localAddr   string
	forwardAddr string
	listenConn  *net.UDPConn

	// Concurrency & Performance: thread-safe State Tracking
	// Using a channel to manage map operations (lock-free state transitions)
	stateChan chan func(*idMap)

	// Tunnels for the client-side forwarding
	tunnels   map[uint32]*net.UDPConn
	tunnelsMu sync.RWMutex

	ctx          context.Context
	cancel       context.CancelFunc
	writeFunc    func(connID uint32, payload []byte) error
	assignConnID func() uint32
}

func NewUDPProtocol() *UDPProtocol {
	u := &UDPProtocol{
		stateChan: make(chan func(*idMap), 100),
		tunnels:   make(map[uint32]*net.UDPConn),
	}
	return u
}

func (u *UDPProtocol) Start(ctx context.Context, opts protocol.StartOptions) error {
	u.ctx, u.cancel = context.WithCancel(ctx)
	u.localAddr = opts.LocalAddr
	u.forwardAddr = opts.ForwardAddr
	u.writeFunc = opts.WriteFunc
	u.assignConnID = opts.AssignConnID

	// Start the state tracker loop
	go u.stateTracker()

	// Bind UDP socket
	if u.localAddr != "" {
		addr, err := net.ResolveUDPAddr("udp", u.localAddr)
		if err != nil {
			return err
		}
		u.listenConn, err = net.ListenUDP("udp", addr)
		if err != nil {
			return err
		}
		// Handle listener loop
		go u.listenerLoop()
	}

	return nil
}

func (u *UDPProtocol) stateTracker() {
	slotsCount := int(IdleTimeout/time.Second) + 1
	state := &idMap{
		addrToConnID: make(map[string]uint32),
		connIDToAddr: make(map[uint32]*net.UDPAddr),
		slots:        make([][]uint32, slotsCount),
		connPos:      make(map[uint32]int),
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-u.ctx.Done():
			return
		case op := <-u.stateChan:
			op(state)
		case <-ticker.C:
			expired := state.slots[state.currentSlot]
			state.slots[state.currentSlot] = nil

			for _, connID := range expired {
				if pos, ok := state.connPos[connID]; ok && pos == state.currentSlot {
					u.handleTimeout(state, connID)
				}
			}
			state.currentSlot = (state.currentSlot + 1) % len(state.slots)
		}
	}
}

func (u *UDPProtocol) handleTimeout(state *idMap, connID uint32) {
	if addr, ok := state.connIDToAddr[connID]; ok {
		delete(state.addrToConnID, addr.String())
		delete(state.connIDToAddr, connID)
	}
	delete(state.connPos, connID)

	u.tunnelsMu.Lock()
	if conn, exists := u.tunnels[connID]; exists {
		conn.Close()
		delete(u.tunnels, connID)
	}
	u.tunnelsMu.Unlock()
}

func (u *UDPProtocol) listenerLoop() {
	buf := make([]byte, 2048)
	var nextConnID uint32 = 1

	for {
		select {
		case <-u.ctx.Done():
			return
		default:
		}

		n, remoteAddr, err := u.listenConn.ReadFromUDP(buf)
		if err != nil {
			continue
		}

		// MTU Management: Enforce 1472-byte limit to prevent fragmentation
		if n > MaxUDPPayloadSize {
			fmt.Printf("[udp] dropped packet exceeding MTU limit %d bytes\n", MaxUDPPayloadSize)
			continue
		}

		// Read packet
		packetData := make([]byte, n)
		copy(packetData, buf[:n])

		addrStr := remoteAddr.String()

		// Thread-safe state tracking using channel
		replyChan := make(chan uint32, 1)
		u.stateChan <- func(state *idMap) {
			connID, exists := state.addrToConnID[addrStr]
			if !exists {
				if u.assignConnID != nil {
					connID = u.assignConnID()
				} else {
					connID = nextConnID
					nextConnID++
				}
				state.addrToConnID[addrStr] = connID
				state.connIDToAddr[connID] = remoteAddr
			}
			refreshTimer(state, connID)
			replyChan <- connID
		}
		connID := <-replyChan

		// Integrity validation: add 4-byte CRC32 header
		payload := make([]byte, 4+len(packetData))
		checksum := crc32.ChecksumIEEE(packetData)
		binary.BigEndian.PutUint32(payload[0:4], checksum)
		copy(payload[4:], packetData)

		if u.writeFunc != nil {
			u.writeFunc(connID, payload)
		}
	}
}

func (u *UDPProtocol) HandlePayload(connID uint32, payload []byte) error {
	// Integrity validation for UDP frames
	if len(payload) < 4 {
		return errors.New("invalid payload: missing checksum")
	}

	checksum := binary.BigEndian.Uint32(payload[0:4])
	data := payload[4:]

	if crc32.ChecksumIEEE(data) != checksum {
		return errors.New("integrity validation failed: invalid checksum")
	}

	// Client-side forwarding
	if u.forwardAddr != "" {
		u.tunnelsMu.RLock()
		conn, exists := u.tunnels[connID]
		u.tunnelsMu.RUnlock()

		if !exists {
			addr, err := net.ResolveUDPAddr("udp", u.forwardAddr)
			if err != nil {
				return err
			}
			// Per-connection goroutine management for UDP streams
			conn, err = net.DialUDP("udp", nil, addr)
			if err != nil {
				return err
			}

			u.tunnelsMu.Lock()
			u.tunnels[connID] = conn
			u.tunnelsMu.Unlock()

			u.stateChan <- func(state *idMap) {
				refreshTimer(state, connID)
			}
			go u.handleForwardConn(connID, conn)
		} else {
			u.stateChan <- func(state *idMap) {
				refreshTimer(state, connID)
			}
		}

		_, err := conn.Write(data)
		return err
	}

	// Server-side response routing
	if u.listenConn != nil {
		replyChan := make(chan *net.UDPAddr, 1)
		u.stateChan <- func(state *idMap) {
			refreshTimer(state, connID)
			replyChan <- state.connIDToAddr[connID]
		}
		remoteAddr := <-replyChan

		if remoteAddr != nil {
			_, err := u.listenConn.WriteToUDP(data, remoteAddr)
			return err
		}
		return fmt.Errorf("unknown connID: %d", connID)
	}

	return nil
}

func (u *UDPProtocol) handleForwardConn(connID uint32, conn *net.UDPConn) {
	buf := make([]byte, 2048)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			return // Connection closed by TimerWheel or Stop
		}

		if n > MaxUDPPayloadSize {
			continue // Drop exceeding MTU
		}

		u.stateChan <- func(state *idMap) {
			refreshTimer(state, connID)
		}

		packetData := make([]byte, n)
		copy(packetData, buf[:n])

		// Integrity validation
		payload := make([]byte, 4+len(packetData))
		checksum := crc32.ChecksumIEEE(packetData)
		binary.BigEndian.PutUint32(payload[0:4], checksum)
		copy(payload[4:], packetData)

		if u.writeFunc != nil {
			u.writeFunc(connID, payload)
		}
	}
}

func (u *UDPProtocol) Stop() error {
	if u.cancel != nil {
		u.cancel()
	}
	if u.listenConn != nil {
		u.listenConn.Close()
	}

	u.tunnelsMu.Lock()
	for _, conn := range u.tunnels {
		conn.Close()
	}
	u.tunnelsMu.Unlock()

	return nil
}

// Compile-time interface check
var _ protocol.TunnelProtocol = (*UDPProtocol)(nil)
