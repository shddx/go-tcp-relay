package hub

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync/atomic"
)

type Hub struct {
	counter  uint64
	listener net.Listener
	users map[uint64]net.Conn
}

func NewHub(listener net.Listener) *Hub {
	return &Hub{
		counter: 0,
		listener: listener,
	}
}

func (h *Hub) Run() {
	for {
		conn, err := h.listener.Accept()

		if err != nil {
			fmt.Println("Could not accept connection", err)
			continue
		}
		id := atomic.AddUint64(&h.counter, 1)
		h.users[id] = conn
		go h.handleConnection(id, conn)
	}
}

const (
	MsgIdentity byte = 0x01 
	MsgList byte = 0x02
	MsgRelay byte = 0x03
)

func (h *Hub) handleConnection(id uint64, conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1)
	_, err := io.ReadFull(conn, buf)
	if err != nil {
		fmt.Println("Could not read message type header", err)
		return
	}
	mType := buf[0]

	switch mType {
	case MsgIdentity:
		handleIdentityMessage(id, conn)
	case MsgList:
	case MsgRelay:
	default:
		fmt.Printf("Message type not recognized: %d", mType)
		return
	}

}

func handleIdentityMessage(id uint64, conn io.Writer) {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, id)
	_, err := conn.Write(buf)
	if err != nil {
		fmt.Println("Error while writing response")
		return
	}
}
