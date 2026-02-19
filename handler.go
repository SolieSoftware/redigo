package main

import (
	"bufio"
	"fmt"
	"strings"
	"net"
)

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("Received:", line)
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		command := strings.ToUpper(parts[0])
		fmt.Println("Command:", command)
		switch command {
		case "SET":
			if len(parts) < 3 {
				conn.Write([]byte("ERR Invalid SET command\n"))
				continue
			}
			key := parts[1]
			value := strings.Join(parts[2:], " ")
			store.Set(key, value)
			conn.Write([]byte("OK\n"))
		case "GET":
			if len(parts) < 2 {
				conn.Write([]byte("ERR Invalid GET command\n"))
				continue
			}
			key := parts[1]
			value, exists := store.Get(key)
			if !exists {
				conn.Write([]byte("ERR Key does not exist\n"))
			} else {
				conn.Write([]byte(fmt.Sprintf("%s\n", value)))
			}
		case "DEL":
			if len(parts) < 2 {
				conn.Write([]byte("ERR Invalid DEL command\n"))
				continue
			}
			key := parts[1]
			store.Delete(key)
			conn.Write([]byte("OK\n"))
		default:
			conn.Write([]byte("ERR Unknown command\n"))
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading from connection:", err)
	}
}
