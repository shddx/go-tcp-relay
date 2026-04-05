package main

import (
	"fmt"
	"net"
	"os"

	"github.com/shddx/go-tcp-relay/internal/hub"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd/server <port>")
		os.Exit(1)
	}

	port := fmt.Sprintf(":%s", os.Args[1])
	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Failed to create listener, err:", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Printf("Listening on %s\n", listener.Addr())

	hub := hub.NewHub(listener)
	hub.Run()
}
