lint: protolint golint

protobuf:
	protoc -I .. --go_out=. --go_opt=paths=source_relative \
               --go-grpc_out=. --go-grpc_opt=paths=source_relative \
               proto/words/words.proto

protolint:
	protolint ../proto

golint:
	golangci-lint run --enable-only gocritic -v ./...
