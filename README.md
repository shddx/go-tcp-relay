# TCP Message Relay Hub

A TCP server that acts as a message relay hub. Clients connect, receive unique IDs, discover other connected clients, and relay messages to each other using a custom binary protocol.

## Build & Run

```
go run ./cmd/server <port>
```

Example:
```
go run ./cmd/server 9000
```

## Run Tests

```
go test ./internal/hub/ -v
```

## Protocol

All multi-byte integers are big-endian. Each message starts with a 1-byte type header.

### Identity (0x01)

Client requests its assigned ID.

Request: `[1B type]`
Response: `[8B user_id]`

### List (0x02)

Client requests IDs of all other connected clients.

Request: `[1B type]`
Response: `[8B count][count * 8B user_ids]`

### Relay (0x03)

Client sends a message to specified recipients. The hub forwards it to each.

Request: `[1B type][1B receiver_count][4B msg_length][receiver_count * 8B receiver_ids][msg_length bytes body]`

Delivered to each receiver as: `[4B msg_length][msg_length bytes body]`

### Constraints

- Max 255 receivers per relay message
- Max message body size: 1,048,576 bytes (1 MB)
- User IDs: unsigned 64-bit integers

### Error handling

The hub closes the connection on:
- Unrecognized message type
- Receiver count exceeding 255
- Message body exceeding 1 MB

Non-existent receiver IDs are silently skipped.

## Project Structure

```
cmd/server/       - Server entry point
internal/hub/     - Hub implementation and tests
pkg/client/       - Client library
pkg/proto/        - Protocol constants
```
