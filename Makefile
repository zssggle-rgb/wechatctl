.PHONY: build install clean test lint

# Build the CLI tool
build:
	go build -o wechat-wecom-transfer .

# Build with XcodeGen
xcodegen: generate
	xcodebuild -project wechat-wecom-transfer.xcodeproj -scheme wechat-wecom-transfer -configuration Release build

# Generate Xcode project
generate:
	xcodegen generate

# Install to /usr/local/bin
install: build
	sudo mv wechat-wecom-transfer /usr/local/bin/

# Clean build artifacts
clean:
	rm -rf wechat-wecom-transfer
	rm -rf wechat-wecom-transfer.xcodeproj
	go clean

# Run tests
test:
	go test ./...

# Run linter
lint:
	golangci-lint run

# Run with verbose output
dev:
	go run main.go --help
