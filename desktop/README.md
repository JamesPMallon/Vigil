# Vigil Desktop Client

Desktop client for Vigil domain monitoring system. Connects to a Vigil server and provides native desktop notifications.

## Building

### Quick Build (Default: localhost:8080)

```bash
./build.sh
```

### Build with Custom Server URL

```bash
SERVER_URL=https://vigil.yourdomain.com ./build.sh
```

### Build for Different Platforms

```bash
# Windows
PLATFORM=windows/amd64 SERVER_URL=https://vigil.example.com ./build.sh

# macOS
PLATFORM=darwin/universal SERVER_URL=https://vigil.example.com ./build.sh

# Linux
PLATFORM=linux/amd64 SERVER_URL=https://vigil.example.com ./build.sh
```

### Manual Build

If you prefer to build manually:

```bash
# Default (localhost:8080)
wails build -platform windows/amd64 -tags webkit2_41 -clean

# With custom server URL
wails build \
  -platform windows/amd64 \
  -tags webkit2_41 \
  -ldflags "-X main.DefaultServerURL=https://vigil.example.com" \
  -clean
```

## Server URL Configuration

The server URL can be set in three ways (priority order):

1. **Build-time** (highest priority): Set via `-ldflags` during build
2. **Runtime**: User can change via Settings in the app
3. **Default**: Falls back to `http://localhost:8080`

### Build-Time Configuration (Recommended)

When distributing to users, build with your production server URL:

```bash
SERVER_URL=https://vigil.company.com ./build.sh
```

This way users don't need to configure the server URL - it's already set.

### Runtime Configuration

Users can always change the server URL by:
1. Click Settings (⚙️) button in app
2. Enter new server URL
3. Click Continue

## Development

### Run in Dev Mode

```bash
wails dev
```

### Frontend Only

```bash
cd frontend
npm install
npm run dev
```

## Distribution

After building, distribute the binary:
- **Windows**: `build/bin/vigil.exe`
- **macOS**: `build/bin/Vigil.app`
- **Linux**: `build/bin/vigil`

## First Run

On first run, the app will:
1. Use the built-in server URL (or localhost:8080)
2. Show login/register screen
3. After authentication, connect to server and start monitoring

## Features

- Native desktop notifications
- Real-time status updates via WebSocket
- SSL certificate monitoring
- Domain uptime tracking
- Multi-platform support (Windows, macOS, Linux)

## Configuration

Configuration is stored at:
- **Windows**: `%APPDATA%\vigil\config.json`
- **macOS**: `~/Library/Application Support/vigil/config.json`
- **Linux**: `~/.config/vigil/config.json`

Contains:
```json
{
  "serverUrl": "https://vigil.example.com",
  "token": "jwt-token",
  "email": "user@example.com"
}
```

## Troubleshooting

### Can't connect to server
- Check server URL in Settings
- Verify server is running: `curl http://your-server/health`
- Check firewall/network

### No notifications
- Check OS notification permissions
- Verify WebSocket connection (check app logs)

### Build errors on Linux
Use the webkit2_41 tag: `-tags webkit2_41`
