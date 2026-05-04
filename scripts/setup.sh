#!/bin/bash
# Setup script for wechat-wecom-transfer

set -e

echo "Setting up wechat-wecom-transfer..."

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
echo "Building wechat-wecom-transfer..."
go build -o wechat-wecom-transfer .

echo ""
echo "Setup complete!"
echo ""
echo "Next steps:"
echo "1. Grant Accessibility permissions:"
echo "   System Settings → Privacy & Security → Accessibility → Add wechat-wecom-transfer"
echo "2. Run: ./wechat-wecom-transfer --help"
