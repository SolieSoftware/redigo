package main


import (
	"net"
	"fmt"
)

func main() {
	store := newStore()
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	// Handle the connection and process commands from the client
	// This is where you would read commands, interact with the store, and write responses back to the client
}