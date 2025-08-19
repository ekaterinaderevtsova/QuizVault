generate-api:
	protoc -I pkg/api/user \
        --go_out=pkg/api/user/gen --go_opt=paths=source_relative \
        --go-grpc_out=pkg/api/user/gen --go-grpc_opt=paths=source_relative \
        pkg/api/user/user.proto
