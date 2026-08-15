# Users service

links:
- https://github.com/connectrpc/connect-go
- https://buf.build/
    - https://protovalidate.com/
- other frameworks:
    - https://go-kratos.dev/docs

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

- Test with:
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