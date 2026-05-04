#!/bin/bash
# Setup script for wechatctl

set -e

echo "Setting up wechatctl..."

# Check for Go
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed"
    exit 1
fi

# Check for XcodeGen
if ! command -v xcodegen &> /dev/null; then
    echo "Installing XcodeGen..."
    brew install xcodegen
fi

# Install cliclick (optional)
if ! command -v cliclick &> /dev/null; then
    echo "Installing cliclick (optional but recommended)..."
    brew install cliclick
fi

# Build the project
echo "Building wechatctl..."
go build -o wechatctl .

echo ""
echo "Setup complete!"
echo ""
echo "Next steps:"
echo "1. Grant Accessibility permissions:"
echo "   System Settings → Privacy & Security → Accessibility → Add wechatctl"
echo "2. Run: ./wechatctl --help"
