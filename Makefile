.PHONY: build install clean test lint

# Build the CLI tool
build:
	go build -o wechatctl .

# Build with XcodeGen
xcodegen: generate
	xcodebuild -project wechatctl.xcodeproj -scheme wechatctl -configuration Release build

# Generate Xcode project
generate:
	xcodegen generate

# Install to /usr/local/bin
install: build
	sudo mv wechatctl /usr/local/bin/

# Clean build artifacts
clean:
	rm -rf wechatctl
	rm -rf wechatctl.xcodeproj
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
