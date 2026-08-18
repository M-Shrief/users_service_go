# Users service
gRPC service to handle Users' authentication & authorization, this iteration uses Go.

## Tech Stack
- Language: Go
- gRPC: ConnectRPC & Buf
- Validation: Protovalidate
- Database: Postgres with Gorm ORM
- Logger: Zerolog

## How To
- Go Paths:
    ```sh
    $ [ -n "$(go env GOBIN)" ] && export PATH="$(go env GOBIN):${PATH}"
    $ [ -n "$(go env GOPATH)" ] && export PATH="$(go env GOPATH)/bin:${PATH}"
    ```
- proto generation:
    - install: `protobuf`, `protoc-gen-go` and ~~`protoc-gen-go-grpc`~~ `protoc-gen-connect-go` packages. 
        ```sh
        $ go install github.com/bufbuild/buf/cmd/buf@latest
        $ go get -tool google.golang.org/protobuf/cmd/protoc-gen-go@latest
        $ go get -tool connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
        ```
    - Run buf:
        ```sh
        $ buf dep update
        $ buf lint
        $ buf generate
        ```

- See `client.sh` for examples of making gRPC calls using `buf curl`. But in general, you can make calls like:
    - HTTP/1.1 POST request:
        ```sh
        $ curl \
            --header "Content-Type: application/json" \
            --data '{"message": "ping"}' \
            http://localhost:3001/ping.v1.PingService/Ping
        ```
    - gRPC request:
        ```sh
        $ buf curl \
            --schema ./protobuf/ping/v1/ping.proto \
            --protocol grpc \
            --http2-prior-knowledge \
            --data '{"message": "ping"}'\
            http://localhost:3001/ping.v1.PingService/Ping
        ```
    - Connect protocol:
        ```sh
        $ buf curl \
            --schema ./protobuf \
            --data '{"message": "ping"}'\
            http://localhost:3001/ping.v1.PingService/Ping
        ```