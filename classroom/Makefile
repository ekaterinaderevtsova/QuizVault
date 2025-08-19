build: ## Build the project
	@echo "Building the project..."
	go build -o main cmd/main.go

start: ## Run the project
	go run cmd/main.go

test: ## Run all tests
	go test ./... -v

lint:
	golangci-lint run

generate-user-api:
	protoc -I pkg/api/user \
        --go_out=pkg/api/user/gen --go_opt=paths=source_relative \
        --go-grpc_out=pkg/api/user/gen --go-grpc_opt=paths=source_relative \
        pkg/api/user/user.proto

generate-classroom-api:
	protoc -I pkg/api/classroom \
        --go_out=pkg/api/classroom/gen --go_opt=paths=source_relative \
        --go-grpc_out=pkg/api/classroom/gen --go-grpc_opt=paths=source_relative \
        pkg/api/classroom/classroom.proto

generate-telegram-bot-api:
	protoc -I pkg/api/telegrambot \
        --go_out=pkg/api/telegrambot/gen --go_opt=paths=source_relative \
        --go-grpc_out=pkg/api/telegrambot/gen --go-grpc_opt=paths=source_relative \
        pkg/api/telegrambot/telegrambot.proto
