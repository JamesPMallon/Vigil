#!/bin/bash

# Vigil Desktop Client Build Script
# This script builds the Wails desktop app with custom server URL

# Default values
PLATFORM="${PLATFORM:-windows/amd64}"
SERVER_URL="${SERVER_URL:-http://localhost:8080}"

# Build with custom server URL injected at build time
echo "Building Vigil Desktop Client..."
echo "Platform: $PLATFORM"
echo "Server URL: $SERVER_URL"

wails build \
  -platform "$PLATFORM" \
  -tags webkit2_41 \
  -ldflags "-X main.DefaultServerURL=$SERVER_URL" \
  -clean

echo ""
echo "Build complete! Binary located at: build/bin/"
