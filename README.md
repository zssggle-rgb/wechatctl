# wechatctl

A macOS CLI tool to automate WeChat client operations using native macOS automation technologies. Designed to be controlled by AI agents like OpenClaw for natural language-driven WeChat interactions.

## Features

- **No database reading** - Works only through UI automation
- **No vision AI** - Pure API-based element detection
- **No unofficial protocols** - Uses only official Apple APIs
- **AppleScript integration** - Native macOS application control
- **Accessibility API** - Full UI element access
- **cliclick support** - Optional precise mouse control
- **JSON output** - Machine-readable results for agent integration
- **MCP compatible** - Designed for AI agent control

## Use Cases

- AI agents (OpenClaw, Claude) controlling WeChat via natural language
- Automated messaging workflows
- Contact and chat management via CLI
- Friend request monitoring and handling

## Requirements

- macOS 12.0 (Monterey) or later
- WeChat for Mac installed and logged in
- Accessibility permissions granted

## Installation

### Prerequisites

1. **Grant Accessibility Permissions**
   ```
   System Settings → Privacy & Security → Accessibility → Add wechatctl
   ```

2. **Install cliclick (optional but recommended)**
   ```bash
   brew install cliclick
   ```

### Build from Source

```bash
git clone https://github.com/zssggle-rgb/wechatctl.git
cd wechatctl
go build -o wechatctl .
```

Or use XcodeGen:

```bash
xcodegen generate
xcodebuild -project wechatctl.xcodeproj -scheme wechatctl -configuration Release build
```

## Usage

### Send a Message

```bash
./wechatctl send --to "Contact Name" --message "Hello from CLI!"
```

### Search Contacts

```bash
./wechatctl search --query "John"
```

### Transfer Messages

```bash
./wechatctl transfer --from "Group A" --to "Group B" --count 10
```

### Watch for Friend Requests

```bash
./wechatctl watch --type friend_request --poll-interval 5s
```

### JSON Output (for AI agents)

```bash
./wechatctl send --to "老板" --message "开会了" --output json
```

## Architecture

```
wechatctl/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command
│   ├── send.go           # Send message command
│   ├── search.go         # Search command
│   ├── transfer.go       # Transfer messages command
│   ├── watch.go          # Monitor for events
│   └── config.go         # Configuration command
├── internal/
│   └── automation/       # Core automation logic
│       ├── wechat.go     # WeChat automation
│       ├── wecom.go      # WeCom automation
│       ├── keyboard.go   # Keyboard simulation
│       ├── mouse.go      # Mouse simulation (cliclick)
│       └── accessibility.go # Accessibility API helpers
├── scripts/              # Helper scripts
└── main.go              # Entry point
```

## Automation Methods

### AppleScript

Primary automation method using `osascript`:

```applescript
tell application "WeChat" to activate
tell application "System Events"
    tell process "WeChat"
        keystroke "Hello"
        keystroke return
    end tell
end tell
```

### Accessibility API

UI element inspection and control through System Events.

### cliclick (Optional)

For precise mouse operations:

```bash
cliclick c:100,200      # Click at (100, 200)
cliclick dc:100,200     # Double click
cliclick rc:100,200     # Right click
```

## Limitations

- Requires WeChat window to be visible and not minimized
- Some operations may require adjusting delays based on system performance
- Screen resolution changes may affect coordinate-based operations

## Contributing

Contributions welcome! Please read the contribution guidelines first.

## License

MIT License
