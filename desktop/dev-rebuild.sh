#!/bin/bash

# Quick rebuild script for Windows development on WSL
echo "🔨 Rebuilding Vigil for Windows..."

cd /home/jpm/code/Vigil/desktop

# Generate bindings
echo "📦 Generating Wails bindings..."
wails generate module 2>/dev/null

# Build frontend
echo "⚛️  Building frontend..."
cd frontend && npm run build

# Build for Windows
echo "🪟 Building Windows executable..."
cd /home/jpm/code/Vigil/desktop
bash build.sh

echo "✅ Build complete! Binary at: build/bin/Vigil.exe"
echo ""
echo "💡 Copy Vigil.exe to Windows and run it to test your changes"
