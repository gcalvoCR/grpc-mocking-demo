# gRPC Client Testing with Mocked Servers

This repository demonstrates how to test gRPC clients by mocking gRPC servers in Go. It provides a practical example of testing client code without relying on actual network calls or external services.

## Repository Contents

This project contains a simple gRPC service implementation and shows how to test the client using mocked servers:

```
.
├── hello.proto              # Protocol buffer definition
├── hellopb/                 # Generated Go code from proto
│   ├── hello.pb.go
│   └── hello_grpc.pb.go
├── server/                  # Real gRPC server implementation
│   └── server.go
├── client/                  # gRPC client implementation and tests
│   ├── client.go
│   └── client_test.go       # ⭐ Main example - shows mocking approach
├── mocks/                   # Mock implementations
│   └── server_mock.go       # Mock server for testing
├── testhelpers/             # Testing utilities
│   └── helpers.go           # Generic test server setup
├── makefile                 # Build automation
├── go.mod                   # Go module file
└── go.sum                   # Go dependencies
```

## Key Example: client_test.go

The main focus of this repository is [`client/client_test.go`](client/client_test.go), which demonstrates how to:

1. **Create an in-memory gRPC server** for testing
2. **Register a mock service** that returns predictable responses
3. **Test client logic** without network dependencies

```go
func Test_SayHello(t *testing.T) {
    // Start test gRPC server with mock implementation
    address, conn, cleanup := testhelpers.StartTestGRPCServer(t, func(s *grpc.Server) {
        hellopb.RegisterGreeterServer(s, &mocks.ServerMock{})
    })
    defer cleanup()

    // Create client and test
    client := pb.NewGreeterClient(conn)
    response, err := client.SayHello(context.Background(), &pb.HelloRequest{
        Name: "Gabriel",
    })
    
    // Assert expected behavior
    require.NoError(t, err)
    require.Equal(t, "Bom dia Gabriel", response.Message)
}
```

## How It Works

1. **Mock Server** ([`mocks/server_mock.go`](mocks/server_mock.go)): Implements the same gRPC interface as the real server but returns predictable responses for testing.

2. **Test Helper** ([`testhelpers/helpers.go`](testhelpers/helpers.go)): Provides `StartTestGRPCServer()` function that creates an in-memory gRPC server, eliminating network overhead and external dependencies.

3. **Client Test** ([`client/client_test.go`](client/client_test.go)): Shows how to use the mock server to test client logic in isolation.

## Running the Example

### Run Tests (Main Focus)
```bash
make test
# or
go test ./client/ -v
```

### Run Real Server and Client (For Comparison)
```bash
# Terminal 1: Start real server
go run server/server.go

# Terminal 2: Run client
go run client/client.go
```

## Benefits of This Approach

- **Fast**: No network calls, tests run in milliseconds
- **Reliable**: No flaky tests due to network issues or server downtime
- **Isolated**: Tests focus on client logic, not server implementation
- **CI/CD Friendly**: No external dependencies required
``

## Regenerating Protocol Buffer Code

If you modify `hello.proto`:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       hello.proto
```
