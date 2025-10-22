# Claude.md - Project Context for AI Assistant

## Project Overview

**Vigil** is a domain and SSL certificate monitoring system with a hybrid client-server architecture:
- **Server**: Centralized Go backend that monitors domains and SSL certificates
- **Desktop Client**: Cross-platform Wails (Go + React) application for native desktop notifications

## Technology Stack

### Server (`/server`)
- **Language**: Go 1.21+
- **Framework**: Gin (HTTP server)
- **WebSocket**: Gorilla WebSocket
- **Database**: SQLite (with support for PostgreSQL/MySQL)
- **Authentication**: JWT tokens with bcrypt password hashing
- **Deployment**: Docker + Docker Compose

### Desktop Client (`/desktop`)
- **Framework**: Wails v2 (Go + React)
- **Frontend**: React 18 + Vite
- **Backend**: Go 1.21+
- **Notifications**: Native OS notifications (Windows, Linux, macOS)
- **System Tray**: Cross-platform tray icon support

## Directory Structure

```
Vigil/
├── server/                    # Backend server application
│   ├── main.go               # HTTP server, routes, handlers
│   ├── auth.go               # JWT authentication
│   ├── config.go             # Configuration management
│   ├── database.go           # Database operations
│   ├── monitor.go            # Background domain monitoring
│   ├── websocket.go          # WebSocket hub for real-time updates
│   ├── schema.sql            # Database schema
│   ├── go.mod/go.sum         # Go dependencies
│   ├── Dockerfile            # Container build
│   ├── docker-compose.yml    # Deployment configuration
│   └── README.md             # Server documentation
│
├── desktop/                   # Wails desktop client
│   ├── main.go               # Wails application entry point
│   ├── app.go                # Main app struct with API methods
│   ├── api_client.go         # HTTP client for server API
│   ├── websocket_client.go   # WebSocket client for real-time updates
│   ├── types.go              # Shared type definitions
│   ├── notifier.go           # Desktop notification interface
│   ├── notifications_*.go    # Platform-specific notification implementations
│   ├── systray_*.go          # Platform-specific system tray implementations
│   ├── icon.go               # Embedded icon assets
│   ├── wails.json            # Wails build configuration
│   ├── go.mod/go.sum         # Go dependencies
│   ├── build.sh              # Build script
│   ├── frontend/             # React frontend
│   │   ├── src/
│   │   │   ├── App.jsx       # Main React component
│   │   │   └── App.css       # Styles
│   │   ├── index.html        # HTML entry point
│   │   ├── vite.config.js    # Vite configuration
│   │   └── package.json      # Frontend dependencies
│   └── README.md             # Desktop client documentation
│
├── ARCHITECTURE.md            # Detailed architecture documentation
├── QUICKSTART.md             # Quick start guide
└── Claude.md                 # This file
```

## Build Instructions

### Prerequisites

#### For Server
- Go 1.21 or later
- Docker and Docker Compose (recommended)

#### For Desktop Client
- Go 1.21 or later
- Node.js and npm
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Platform-specific dependencies:

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install -y pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
```

**Ubuntu 22.04 or earlier:**
```bash
sudo apt install -y pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.0-dev
```

**Fedora/RHEL:**
```bash
sudo dnf install pkg-config gcc-c++ gtk3-devel webkit2gtk4.1-devel
```

**macOS:**
```bash
xcode-select --install
```

**Windows:**
- Install MinGW-w64 or use WSL2 for development

### Building the Server

**Using Docker (Recommended):**
```bash
cd server
docker-compose up -d
```

**Manual build:**
```bash
cd server
export SERVER_PORT=8080
export DB_PATH=./vigil.db
export JWT_SECRET=change-this-secret-in-production
go run .
```

### Building the Desktop Client

**Development mode (hot reload):**
```bash
cd desktop
wails dev
```

**Production build:**
```bash
cd desktop
wails build
```

**Build for specific platforms:**
```bash
wails build -platform windows/amd64
wails build -platform darwin/universal
wails build -platform linux/amd64
```

**Output location:** `desktop/build/bin/`

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user (returns JWT token)

### Domains (Protected - requires JWT)
- `GET /api/domains` - Get all domains for authenticated user
- `POST /api/domains` - Add new domain
- `PUT /api/domains/:id` - Update domain
- `DELETE /api/domains/:id` - Delete domain
- `POST /api/domains/:id/check` - Trigger immediate check
- `GET /api/domains/:id/history` - Get domain status history

### WebSocket
- `GET /api/ws` - WebSocket connection for real-time updates

### Health Check
- `GET /health` - Server health check

## Data Flow

### Adding a Domain
1. Desktop client calls `AddDomain()` → HTTP POST to server
2. Server saves domain to database
3. Server triggers immediate check
4. Monitor updates domain status
5. Server broadcasts status via WebSocket
6. All connected clients receive update
7. Desktop client shows notification

### Background Monitoring
1. Server monitor runs every 10 seconds
2. Checks domains that are due for checking (based on their check intervals)
3. Performs HTTP status check and SSL certificate validation
4. Saves status to database
5. Broadcasts changes via WebSocket
6. Desktop clients receive updates and show notifications

### Real-time Updates
1. Desktop client establishes WebSocket connection on startup
2. Server broadcasts domain status changes to all connected clients
3. Desktop client receives update and shows OS notification if status changed
4. Auto-reconnect on disconnect

## Configuration

### Server Environment Variables
```bash
SERVER_PORT=8080              # Server listening port
DB_PATH=/data/vigil.db       # SQLite database file path
JWT_SECRET=your-secret-key    # JWT signing key (REQUIRED, must be secure)
```

### Desktop Client Configuration
Stored automatically in platform-specific locations:
- **Windows**: `%APPDATA%\vigil\config.json`
- **macOS**: `~/Library/Application Support/vigil/config.json`
- **Linux**: `~/.config/vigil/config.json`

Contents:
```json
{
  "serverUrl": "https://vigil.example.com",
  "token": "jwt-token-here",
  "email": "user@example.com"
}
```

## Key Files Reference

### Server Files
- `server/main.go` - HTTP server setup, routes, middleware, handlers
- `server/auth.go` - JWT generation, validation, password hashing, auth middleware
- `server/websocket.go` - WebSocket hub, client management, broadcasting
- `server/monitor.go` - Background goroutine that checks domains periodically
- `server/database.go` - SQLite operations, queries, migrations
- `server/config.go` - Environment variable loading and configuration

### Desktop Client Files
- `desktop/main.go` - Wails application entry point, window configuration
- `desktop/app.go` - Main app struct, API methods exposed to frontend
- `desktop/api_client.go` - HTTP client wrapper for server API calls
- `desktop/websocket_client.go` - WebSocket client with auto-reconnect
- `desktop/notifier.go` - Cross-platform notification interface
- `desktop/notifications_*.go` - Platform-specific notification implementations
- `desktop/systray_*.go` - Platform-specific system tray implementations
- `desktop/types.go` - Shared structs (Domain, DomainStatus, Config, etc.)
- `desktop/icon.go` - Embedded icon assets for tray

### Frontend Files
- `desktop/frontend/src/App.jsx` - Main React component
- `desktop/frontend/src/App.css` - Styles
- `desktop/frontend/vite.config.js` - Vite build configuration
- `desktop/wails.json` - Wails build configuration

## Common Development Tasks

### Starting Development Environment
```bash
# Terminal 1: Start server
cd server
docker-compose up

# Terminal 2: Start desktop client in dev mode
cd desktop
wails dev
```

### Testing the Server API
```bash
# Register user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Add domain (replace TOKEN)
curl -X POST http://localhost:8080/api/domains \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer TOKEN" \
  -d '{"domain":"example.com","checkInterval":300}'
```

### Building for Production
```bash
# Build server container
cd server
docker-compose build

# Build desktop client
cd desktop
wails build
```

### Checking Logs
```bash
# Server logs
cd server
docker-compose logs -f

# Desktop client logs
# Printed to stdout when running wails dev or the built binary
```

## Architecture Highlights

### Multi-tenant Design
- Each user has their own set of domains
- JWT authentication ensures data isolation
- Domains are tied to user IDs in the database

### Real-time Updates
- WebSocket connection for live status updates
- Automatic reconnection on disconnect
- Heartbeat ping/pong to keep connection alive

### Desktop Notifications
- Native OS notifications on status changes
- Platform-specific implementations (Windows, Linux, macOS)
- Shows alerts for: domain down, domain up, SSL expiring

### System Tray Integration
- Always-running background application
- Tray icon shows connection status
- Right-click menu for quick actions
- Minimize to tray functionality

## Security Considerations

1. **JWT Secret**: Must be changed from default in production
2. **CORS**: Configure allowed origins for production deployment
3. **HTTPS**: Server should use TLS in production (reverse proxy with Let's Encrypt)
4. **Password Hashing**: bcrypt with proper cost factor
5. **Token Expiration**: JWT tokens expire after 24 hours
6. **Rate Limiting**: Should be added for production use

## Deployment

### Server Deployment
1. Deploy to VPS (DigitalOcean, AWS, etc.)
2. Clone repository
3. Set environment variables (especially JWT_SECRET)
4. Run `docker-compose up -d`
5. Set up reverse proxy (Nginx/Caddy) with SSL
6. Configure firewall to allow ports 80, 443

### Desktop Client Distribution
1. Build for all target platforms using Wails
2. Distribute executables to users
3. Users install and configure server URL
4. Users register/login and start monitoring

## Troubleshooting

### Server Issues
- Check logs: `docker-compose logs -f`
- Verify health: `curl http://localhost:8080/health`
- Check database: SQLite file at configured DB_PATH

### Desktop Client Issues
- Check config file location (see Configuration section)
- Verify server URL is accessible
- Check notification permissions in OS settings
- Test WebSocket connection separately

### Build Issues
- **pkg-config not found**: Install platform dependencies (see Prerequisites)
- **WebKit errors**: Install WebKit2GTK development packages
- **Frontend build errors**: Run `npm install` in `desktop/frontend/`

## WSL2 Specific Notes

When developing in WSL2:
1. Server can run in WSL2 normally
2. Desktop client GUI requires X server on Windows (VcXsrv, X410)
3. Set DISPLAY: `export DISPLAY=$(cat /etc/resolv.conf | grep nameserver | awk '{print $2}'):0`
4. Alternatively, build for Windows: `wails build -platform windows`

## Future Enhancements

- Web-based client (browser access without desktop app)
- Email notifications for alerts
- Slack/Discord webhook integrations
- Custom alert rules and thresholds
- Uptime reports and analytics
- PostgreSQL/MySQL database support
- Multi-language support

## References

- Wails Documentation: https://wails.io/docs/introduction
- Go Documentation: https://go.dev/doc/
- React Documentation: https://react.dev/
- Gin Framework: https://gin-gonic.com/docs/
- Gorilla WebSocket: https://github.com/gorilla/websocket

## Important Notes for AI Assistants

1. The desktop client is in `/desktop`, not the project root
2. Build instructions differ for server vs desktop client
3. Desktop client requires platform-specific dependencies
4. Server should be started before desktop client in development
5. JWT_SECRET must be set for server to work
6. WebSocket connection is critical for real-time updates
7. Frontend code is React, exposed to Wails via `app.go` methods
8. When making changes, consider both server and client impacts
