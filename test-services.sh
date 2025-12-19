#!/bin/bash

# Test script for the authentication platform
echo "Testing Go gRPC Authentication Platform..."

# Check if services are running
echo "Checking if services are running..."

# Test auth service health
echo "Testing Auth Service (port 50051)..."
if nc -z localhost 50051; then
    echo "✓ Auth Service is running"
else
    echo "✗ Auth Service is not running"
fi

# Test notification service health  
echo "Testing Notification Service (port 50052)..."
if nc -z localhost 50052; then
    echo "✓ Notification Service is running"
else
    echo "✗ Notification Service is not running"
fi

# Test PostgreSQL
echo "Testing PostgreSQL (port 5432)..."
if nc -z localhost 5432; then
    echo "✓ PostgreSQL is running"
else
    echo "✗ PostgreSQL is not running"
fi

# Test Redis
echo "Testing Redis (port 6379)..."
if nc -z localhost 6379; then
    echo "✓ Redis is running"
else
    echo "✗ Redis is not running"
fi

echo ""
echo "If all services are running, you can test the API with grpcurl:"
echo ""
echo "# Register a user:"
echo 'grpcurl -plaintext -d '"'"'{"email": "test@example.com", "password": "password123"}'"'"' localhost:50051 auth.AuthService/Register'
echo ""
echo "# Login:"
echo 'grpcurl -plaintext -d '"'"'{"email": "test@example.com", "password": "password123"}'"'"' localhost:50051 auth.AuthService/Login'
echo ""
echo "Setup complete! Check the README.md for detailed usage instructions."