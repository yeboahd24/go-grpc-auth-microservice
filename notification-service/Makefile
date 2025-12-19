.PHONY: proto build run clean

proto: ## Generate protobuf files
	protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/notification.proto

build: proto ## Build the service
	go build -o bin/notification-service cmd/main.go

run: ## Run the service
	go run cmd/main.go

clean: ## Clean generated files
	rm -rf proto/*.pb.go bin/