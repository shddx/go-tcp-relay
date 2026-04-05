package hub

import (
	"net"
	"slices"
	"testing"

	"github.com/shddx/go-tcp-relay/pkg/client"
	"github.com/shddx/go-tcp-relay/pkg/proto"
)

func TestIdentityMessage(t *testing.T) {
	addr := createHub(t)
	client := connect(addr, t)

	actual := mustGetIdentity(t, client)

	if actual != 1 {
		t.Fatalf("expected response id to be=%d but got %d", 1, actual)
	}
}

func TestListMessageWithEmptyHub(t *testing.T) {
	addr := createHub(t)
	client := connect(addr, t)

	actual := mustGetList(t, client)

	expected := []uint64{}
	assertIDs(t, actual, expected)
}

func TestListMessageWithConnectedClients(t *testing.T) {
	addr := createHub(t)
	mainClient := connect(addr, t)
	connect(addr, t).GetIdentity()
	connect(addr, t).GetIdentity()

	actual := mustGetList(t, mainClient)

	expected := []uint64{2, 3}
	assertIDs(t, actual, expected)
}

func TestRelayMessage(t *testing.T) {
	addr := createHub(t)
	client := connect(addr, t)
	other := connect(addr, t)

	ids := []uint64{mustGetIdentity(t, client), mustGetIdentity(t, other)}
	if err := client.RelayMessage(ids, []byte("Test message")); err != nil {
		t.Fatal(err)
	}

	received := mustReadMessage(t, other)

	if received != "Test message" {
		t.Fatalf("expected other client's received message to be 'Test message', but was '%s'", received)
	}
	selfReceived := mustReadMessage(t, client)

	if selfReceived != "Test message" {
		t.Fatalf("expected self to receive message 'Test message', but was '%s'", selfReceived)
	}
}

func TestRelayNonExisting(t *testing.T) {
	addr := createHub(t)
	client := connect(addr, t)

	client.RelayMessage([]uint64{999, mustGetIdentity(t, client)}, []byte("Delivered for self"))

	received, err := client.ReadMessage()
	if err != nil {
		t.Fatalf("expected no error when reading message")
	}
	if received != "Delivered for self" {
		t.Fatalf("expected self to receive message 'Test message', but was '%s'", received)
	}
}

func TestRelayTooManyIds(t *testing.T) {
	addr := createHub(t)
	client := connect(addr, t)

	ids := make([]uint64, 256)

	client.RelayMessage(ids, []byte("Not delivered"))

	_, err := client.ReadMessage()

	if err == nil {
		t.Fatalf("expected connection closed")
	}
}

func TestRelayMessageTooBig(t *testing.T) {
	addr := createHub(t)
	client := connect(addr, t)

	msg := make([]byte, 1024*1024+1)

	client.RelayMessage([]uint64{mustGetIdentity(t, client)}, msg)

	_, err := client.ReadMessage()

	if err == nil {
		t.Fatalf("expected connection closed")
	}
}

func TestRelayBigValidMessage(t *testing.T) {
	addr := createHub(t)
	c := connect(addr, t)
	other := connect(addr, t)

	msg := make([]byte, proto.MaxMessageSize)
	ids := []uint64{mustGetIdentity(t, other)}
	c.RelayMessage(ids, msg)

	received := mustReadMessage(t, other)

	if !slices.Equal([]byte(received), msg) {
		t.Fatal("expected other client to receive a message")
	}
}

func TestSendWrongType(t *testing.T) {

	addr := createHub(t)

	con, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal("Could not connect to the server", err)
	}
	t.Cleanup(func() { con.Close() })

	c := client.New(con)
	buf := make([]byte, 15)
	buf[0] = 0x20

	_, err = con.Write(buf)

	_, err = c.ReadMessage()

	if err == nil {
		t.Fatal("expected connection closed")
	}
}

func createHub(t *testing.T) string {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal("could not create listener:", err)
	}
	hub := NewHub(listener)
	go hub.Run()

	t.Cleanup(func() { listener.Close() })

	return listener.Addr().String()
}

func connect(addr string, t *testing.T) *client.Client {
	con, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal("Could not connect to the server", err)
	}
	t.Cleanup(func() { con.Close() })
	return client.New(con)
}

func mustGetIdentity(t *testing.T, c *client.Client) uint64 {
	t.Helper()
	id, err := c.GetIdentity()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mustGetList(t *testing.T, c *client.Client) []uint64 {
	t.Helper()
	ids, err := c.GetIdList()
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func mustReadMessage(t *testing.T, c *client.Client) string {
	t.Helper()
	msg, err := c.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func assertIDs(t *testing.T, actual []uint64, expected []uint64) {
	slices.Sort(actual)
	slices.Sort(expected)

	if !slices.Equal(actual, expected) {
		t.Fatalf("expected response id to be %v but got %v", expected, actual)
	}
}
