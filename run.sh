#!/bin/bash

# Build and run script for URL Shortener Service

set -e

echo "🔧 Building URL Shortener Service..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
MIN_VERSION="1.21"

if [ "$(printf '%s\n' "$MIN_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$MIN_VERSION" ]; then
    echo "❌ Go version $GO_VERSION is too old. Please install Go $MIN_VERSION or later."
    exit 1
fi

# Check if MongoDB is running (optional check)
if ! command -v mongosh &> /dev/null && ! command -v mongo &> /dev/null; then
    echo "⚠️  MongoDB CLI tools not found. Make sure MongoDB is running."
fi

# Download dependencies
echo "📦 Downloading dependencies..."
go mod tidy

# Build the application
echo "🔨 Building application..."
mkdir -p build
go build -o build/url-shortener main.go

# Check if MongoDB is accessible
echo "🔍 Checking MongoDB connection..."
MONGO_URL=${MONGO_URL:-"mongodb://localhost:27017"}
if timeout 5 bash -c "</dev/tcp/localhost/27017" 2>/dev/null; then
    echo "✅ MongoDB is accessible"
else
    echo "⚠️  MongoDB not accessible on localhost:27017"
    echo "   You can:"
    echo "   1. Start MongoDB locally"
    echo "   2. Use Docker: docker run -d -p 27017:27017 mongo:7.0"
    echo "   3. Use docker-compose: docker-compose up -d mongodb"
    echo "   4. Update MONGO_URL in etc/shortener-api.yaml"
fi

# Create logs directory
mkdir -p logs

echo ""
echo "🚀 Starting URL Shortener Service..."
echo "   API Server: http://localhost:8888"
echo "   Web Interface: http://localhost:3000"
echo ""
echo "📖 API Documentation:"
echo "   POST   /shorten              - Create short URL"
echo "   GET    /shorten/{code}       - Get original URL"
echo "   PUT    /shorten/{code}       - Update URL"
echo "   DELETE /shorten/{code}       - Delete URL"
echo "   GET    /shorten/{code}/stats - Get statistics"
echo ""
echo "🎯 Frontend Features:"
echo "   • URL shortening interface"
echo "   • URL management dashboard"
echo "   • Statistics viewing"
echo "   • Automatic redirects"
echo ""
echo "Press Ctrl+C to stop the service"
echo ""

# Run the application
exec ./build/url-shortener
