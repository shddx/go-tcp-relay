package client

import (
	"encoding/binary"
	"io"
	"net"

	"github.com/shddx/go-tcp-relay/pkg/proto"
)

type Client struct {
	conn net.Conn
}

func New(conn net.Conn) *Client {
	return &Client{conn}
}

func (c *Client) GetIdentity() (uint64, error) {
	payload := make([]byte, 1)

	payload[0] = proto.MsgIdentity
	_, err := c.conn.Write(payload)

	if err != nil {
		return 0, err
	}

	resp := make([]byte, 8)
	_, err = io.ReadFull(c.conn, resp)
	if err != nil {
		return 0, err
	}

	return binary.BigEndian.Uint64(resp), nil
}

func (c *Client) GetIdList() ([]uint64, error) {
	payload := make([]byte, 1)
	payload[0] = proto.MsgList

	_, err := c.conn.Write(payload)
	if err != nil {
		return nil, err
	}

	resp := make([]byte, 8)
	_, err = io.ReadFull(c.conn, resp)

	if err != nil {
		return nil, err
	}

	size := binary.BigEndian.Uint64(resp)

	buf := make([]byte, 8*size)

	_, err = io.ReadFull(c.conn, buf)
	if err != nil {
		return nil, err
	}

	result := make([]uint64, 0, size)
	for i := range size {
		id := binary.BigEndian.Uint64(buf[i*8 : (i+1)*8])
		result = append(result, id)
	}
	return result, nil
}

const RelayHeaderSize = 1 + 1 + 4

func (c *Client) RelayMessage(ids []uint64, msg []byte) error {

	payload := make([]byte, RelayHeaderSize+8*len(ids)+len(msg))
	payload[0] = proto.MsgRelay
	payload[1] = uint8(len(ids))

	binary.BigEndian.PutUint32(payload[2:], uint32(len(msg)))

	for i, id := range ids {
		binary.BigEndian.PutUint64(payload[RelayHeaderSize+i*8:], id)
	}
	copy(payload[RelayHeaderSize+8*len(ids):], msg)

	_, err := c.conn.Write(payload)
	return err
}

func (c *Client) ReadMessage() (string, error) {
	buf := make([]byte, 4)
	_, err := io.ReadFull(c.conn, buf)
	if err != nil {
		return "", err
	}

	size := binary.BigEndian.Uint32(buf)

	buf = make([]byte, size)
	_, err = io.ReadFull(c.conn, buf)
	if err != nil {
		return "", err
	}

	return string(buf), nil
}
