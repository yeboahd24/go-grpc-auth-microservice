#!/bin/bash

# Install protoc plugins (run once)
echo "Installing protoc plugins..."
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate auth service proto
echo "Generating auth service protobuf files..."
cd auth-service
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/auth.proto

# Generate notification service proto
echo "Generating notification service protobuf files..."
cd ../notification-service
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/notification.proto

echo "✓ Protobuf generation complete!"
