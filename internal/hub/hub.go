package hub

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/shddx/go-tcp-relay/pkg/proto"
)

type Hub struct {
	counter     uint64
	listener    net.Listener
	connections map[uint64]net.Conn
	lock        sync.RWMutex
}

func NewHub(listener net.Listener) *Hub {
	return &Hub{
		counter:     0,
		listener:    listener,
		connections: make(map[uint64]net.Conn),
	}
}

func (h *Hub) Run() {
	for {
		conn, err := h.listener.Accept()

		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				slog.Info("Listener closed, shutting down")
				return
			}
			slog.Error("Could not accept connection", "error", err)
			continue
		}

		id := atomic.AddUint64(&h.counter, 1)
		h.lock.Lock()
		h.connections[id] = conn
		h.lock.Unlock()
		go h.handleConnection(id, conn)
	}
}

func (h *Hub) handleConnection(id uint64, conn net.Conn) {
	defer func() {
		conn.Close()
		h.lock.Lock()
		delete(h.connections, id)
		h.lock.Unlock()
	}()

	for {
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 1)
		_, err := io.ReadFull(conn, buf)
		if err != nil {
			slog.Warn("Could not read message type header", "id", id, "error", err)
			return
		}
		mType := buf[0]

		switch mType {
		case proto.MsgIdentity:
			if err := handleIdentityMessage(id, conn); err != nil {
				return
			}
		case proto.MsgList:
			if err := h.handleListMessage(id, conn); err != nil {
				return
			}
		case proto.MsgRelay:
			if err := h.handleRelayMessage(conn); err != nil {
				return
			}
		default:
			return
		}
	}

}

func (h *Hub) handleRelayMessage(conn net.Conn) error {
	buf := make([]byte, 1)

	_, err := io.ReadFull(conn, buf)
	if err != nil {
		return err
	}
	addrSize := buf[0]

	if addrSize > proto.MaxIdsAmount {
		return fmt.Errorf("found %d addresses but only %d allowed", addrSize, proto.MaxIdsAmount)
	}
	buf = make([]byte, 4)
	_, err = io.ReadFull(conn, buf)
	if err != nil {
		return err
	}

	msgSize := binary.BigEndian.Uint32(buf)
	if msgSize > proto.MaxMessageSize {
		return fmt.Errorf("msg size: %d but max allowed size: %d", msgSize, proto.MaxMessageSize)
	}

	buf = make([]byte, 8*uint32(addrSize)+msgSize)
	_, err = io.ReadFull(conn, buf)
	if err != nil {
		return err
	}

	ids := make([]uint64, 0, addrSize)

	for i := range addrSize {
		addr := binary.BigEndian.Uint64(buf[i*8:])
		ids = append(ids, addr)
	}
	h.sendMessages(ids, buf[8*addrSize:])
	return nil
}

func (h *Hub) sendMessages(ids []uint64, msg []byte) error {
	h.lock.RLock()
	defer h.lock.RUnlock()
	payload := make([]byte, 4+len(msg))
	binary.BigEndian.PutUint32(payload, uint32(len(msg)))
	copy(payload[4:], msg)
	for _, id := range ids {
		conn := h.connections[id]
		if conn == nil {
			slog.Warn("client not found, skipping", "id", id)
			continue
		}
		_, err := conn.Write(payload)
		if err != nil {
			return fmt.Errorf("Error relaying message to the client with id:%d, err: %w\n", id, err)
		}
	}
	return nil
}

func (h *Hub) handleListMessage(id uint64, conn io.Writer) error {
	h.lock.RLock()

	size := len(h.connections)
	buf := make([]byte, 8*size)

	binary.BigEndian.PutUint64(buf, uint64(size-1))

	i := 1
	for key := range h.connections {
		if key != id {
			binary.BigEndian.PutUint64(buf[i*8:], key)
			i++
		}
	}
	h.lock.RUnlock()
	_, err := conn.Write(buf)
	if err != nil {
		return fmt.Errorf("Error while writing response: %w", err)
	}
	return nil
}

func handleIdentityMessage(id uint64, conn io.Writer) error {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, id)
	_, err := conn.Write(buf)
	if err != nil {
		return fmt.Errorf("Error while writing a response: %w", err)
	}
	return nil
}
