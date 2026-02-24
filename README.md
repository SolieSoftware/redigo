# Redigo

A lightweight, Redis-inspired key-value store written in Go. Redigo implements a TCP server that accepts simple text commands to set, get, and delete data in memory, with TTL (time-to-live) expiry support.

## Features

- TCP server listening on port `6379` (Redis default)
- Concurrent client connections via goroutines
- Thread-safe store using `sync.RWMutex`
- Key expiry with TTL support
- Zero external dependencies — standard library only

## Commands

| Command | Syntax | Description |
|---|---|---|
| `SET` | `SET <key> <value>` | Store a key-value pair (value may contain spaces) |
| `GET` | `GET <key>` | Retrieve the value for a key |
| `DEL` | `DEL <key>` | Delete a key from the store |

## Getting Started

### Prerequisites

- Go 1.22.2 or later

### Run the server

```bash
git clone https://github.com/SolieSoftware/redigo.git
cd redigo
go run .
```

The server will start listening on `localhost:6379`.

### Connect with netcat

```bash
nc localhost 6379
```

Then issue commands:

```
SET name Alice
GET name
SET greeting Hello World
GET greeting
DEL name
GET name
```

## Project Structure

```
redigo/
├── main.go       # Entry point — starts TCP server and accepts connections
├── handler.go    # Parses and dispatches client commands
├── store.go      # Thread-safe in-memory key-value store with TTL support
├── client/
│   └── main.go   # CLI client (work in progress)
└── go.mod
```

## Architecture

- **One goroutine per connection** — each accepted TCP connection is handled concurrently.
- **Read-write locking** — the store uses `sync.RWMutex` so concurrent reads are non-blocking.
- **Line-delimited protocol** — commands are plain text, newline-terminated, similar in spirit to the Redis protocol but simplified.

## Status

Early development. Core SET/GET/DEL commands work. The store's TTL expiry check is wired into `Get()`, but `Set()` does not yet accept a TTL argument — keys cannot be assigned an expiry time via the command protocol yet.

## License

MIT
