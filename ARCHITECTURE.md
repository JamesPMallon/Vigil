# Vigil - Hybrid Architecture Documentation

## Overview

Vigil has been transformed from a standalone desktop application into a **hybrid client-server architecture**:

- **Server**: Centralized Go HTTP/WebSocket server that manages all domains and performs monitoring
- **Desktop Client**: Wails app that connects to the server and displays real-time status with native desktop notifications

## Architecture Diagram

```
┌─────────────────────────────────────────────────┐
│              Vigil Server (Go)                  │
│  ┌──────────────────────────────────────────┐  │
│  │  HTTP REST API (Gin Framework)           │  │
│  │  - User authentication (JWT)             │  │
│  │  - Domain CRUD operations                │  │
│  │  - Manual check triggers                 │  │
│  └──────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────┐  │
│  │  WebSocket Server                        │  │
│  │  - Real-time status broadcasts           │  │
│  │  - Client connection management          │  │
│  └──────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────┐  │
│  │  Monitor Service (Background)            │  │
│  │  - Periodic HTTP/SSL checks              │  │
│  │  - Status history tracking               │  │
│  │  - Broadcasts changes via WebSocket      │  │
│  └──────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────┐  │
│  │  SQLite Database                         │  │
│  │  - Users & authentication                │  │
│  │  - Domains (multi-tenant)                │  │
│  │  - Status history                        │  │
│  └──────────────────────────────────────────┘  │
└─────────────────────────────────────────────────┘
                      ▲
                      │ HTTP/WebSocket
                      │
         ┌────────────┼────────────┐
         │            │            │
         ▼            ▼            ▼
    ┌────────┐  ┌────────┐  ┌────────┐
    │ Wails  │  │ Wails  │  │  Web   │
    │Desktop │  │Desktop │  │Browser │
    │Client 1│  │Client 2│  │(future)│
    └────────┘  └────────┘  └────────┘
        │
        ▼
    Native OS
  Notifications
```

## Directory Structure

```
Vigil/
├── server/                    # Server application
│   ├── main.go               # HTTP server & routes
│   ├── auth.go               # JWT authentication
│   ├── config.go             # Configuration management
│   ├── database.go           # Database layer
│   ├── monitor.go            # Background monitoring
│   ├── websocket.go          # WebSocket hub
│   ├── schema.sql            # Database schema
│   ├── go.mod                # Go dependencies
│   ├── Dockerfile            # Container image
│   ├── docker-compose.yml    # Docker deployment
│   ├── .env.example          # Environment template
│   └── README.md             # Server documentation
│
├── app.go                    # Wails app (desktop client)
├── api_client.go             # HTTP API client
├── websocket_client.go       # WebSocket client
├── types.go                  # Shared type definitions
├── notifier.go               # Desktop notification abstraction
├── notifications_*.go        # Platform-specific notifications
│
├── frontend/                 # React frontend (needs auth UI)
│   ├── src/
│   │   ├── App.jsx          # Main UI component
│   │   └── App.css          # Styles
│   └── ...
│
└── (old files to be removed)
    ├── database.go           # Replaced by server/database.go
    ├── monitor.go            # Replaced by server/monitor.go
    └── schema.sql            # Replaced by server/schema.sql
```

## Components

### Server Components

#### 1. **HTTP REST API** (server/main.go)
- **Gin framework** for routing
- **CORS enabled** for cross-origin requests
- **Endpoints**:
  - `POST /api/auth/register` - User registration
  - `POST /api/auth/login` - User login
  - `GET /api/domains` - List user's domains
  - `POST /api/domains` - Add domain
  - `PUT /api/domains/:id` - Update domain
  - `DELETE /api/domains/:id` - Delete domain
  - `POST /api/domains/:id/check` - Trigger check
  - `GET /api/domains/:id/history` - Get history
  - `GET /api/ws` - WebSocket connection

#### 2. **Authentication** (server/auth.go)
- **JWT tokens** (24-hour expiration)
- **bcrypt password hashing**
- **Middleware** for protected routes
- **Multi-user support**

#### 3. **WebSocket Hub** (server/websocket.go)
- **Gorilla WebSocket** implementation
- **Broadcast system** for real-time updates
- **Auto-reconnect** support
- **Ping/pong** keep-alive

#### 4. **Monitor Service** (server/monitor.go)
- **Background goroutine** checks all domains
- **Configurable intervals** per domain
- **HTTP + SSL certificate** checking
- **Broadcasts status changes** to all connected clients
- **No notifications** (handled by clients)

#### 5. **Database** (server/database.go)
- **SQLite** (can be swapped for PostgreSQL/MySQL)
- **Multi-tenant** (domains belong to users)
- **Tables**: users, domains, domain_status

### Desktop Client Components

#### 1. **App (Wails)** (app.go)
- **Configuration management** (saves server URL, token locally)
- **API client wrapper** methods
- **WebSocket connection** management
- **Desktop notifications** via Notifier

#### 2. **API Client** (api_client.go)
- **HTTP client** for REST API calls
- **Token management**
- **Error handling**
- Maps to same method signatures as old app

#### 3. **WebSocket Client** (websocket_client.go)
- **Real-time status updates** from server
- **Auto-reconnect** on disconnect
- **Triggers desktop notifications** based on status changes
- **Keep-alive** ping/pong

#### 4. **Notifier** (notifier.go, notifications_*.go)
- **Cross-platform** desktop notifications
- **Platform-specific** implementations (Windows/Linux/macOS)
- **Triggered by** WebSocket status updates

### Frontend (React)

**Current state**: Existing UI works but needs auth added

**TODO**: Add authentication UI
- Login/Register forms
- Server URL configuration
- Auth state management
- Token storage

## Data Flow

### 1. **User Adds Domain**
```
Desktop Client → HTTP POST /api/domains → Server
                                          ↓
                                    Saves to DB
                                          ↓
                                    Triggers immediate check
                                          ↓
                                    Broadcasts status via WebSocket
                                          ↓
Desktop Client ← WebSocket ← All Connected Clients
     ↓
Displays notification
```

### 2. **Monitor Background Check**
```
Server Monitor (every 10s)
     ↓
Checks domains due for check
     ↓
Performs HTTP/SSL check
     ↓
Saves status to DB
     ↓
Broadcasts via WebSocket
     ↓
All Desktop Clients receive update
     ↓
Show notification if status changed
```

### 3. **Real-time Updates**
```
Server detects domain down
     ↓
WebSocket broadcast → All connected clients
     ↓
Each client shows OS notification
     ↓
User sees desktop alert immediately
```

## Deployment

### Server Deployment

**Using Docker (Recommended)**:
```bash
cd server
docker-compose up -d
```

**Manual**:
```bash
cd server
export SERVER_PORT=8080
export DB_PATH=./vigil.db
export JWT_SECRET=change-this-in-production
go run .
```

**Production**:
- Deploy to VPS (DigitalOcean, AWS EC2, etc.)
- Use Docker Compose
- Set up reverse proxy (Nginx/Caddy) with SSL
- Configure firewall
- **Change JWT_SECRET!**

### Desktop Client Deployment

1. **Build with Wails**:
```bash
wails build
```

2. **Distribute executables**:
   - Windows: `build/bin/vigil.exe`
   - macOS: `build/bin/Vigil.app`
   - Linux: `build/bin/vigil`

3. **User Setup**:
   - Install desktop app
   - Enter server URL (e.g., `https://vigil.yourdomain.com`)
   - Register or login
   - App connects and shows domains

## Configuration

### Server Environment Variables

```bash
SERVER_PORT=8080              # Server port
DB_PATH=./vigil.db           # Database file path
JWT_SECRET=your-secret-key   # JWT signing key (REQUIRED)
```

### Desktop Client

Configuration stored in:
- **Windows**: `%APPDATA%\vigil\config.json`
- **macOS**: `~/Library/Application Support/vigil/config.json`
- **Linux**: `~/.config/vigil/config.json`

Contains:
```json
{
  "serverUrl": "https://vigil.example.com",
  "token": "jwt-token-here",
  "email": "user@example.com"
}
```

## Benefits of This Architecture

### ✅ Centralized Management
- Single server manages all domains
- All users see the same data
- One place to configure

### ✅ Desktop Notifications
- Native OS notifications
- Always-running background app
- System tray integration possible

### ✅ Multi-User Access
- Team members can all monitor
- Web browser access (future)
- Mobile app possible (future)

### ✅ Scalable
- Server can be upgraded independently
- Desktop clients are lightweight
- Can add load balancing

### ✅ Flexible Deployment
- Server on cloud
- Clients on user machines
- Self-hosted option

## Next Steps

### Immediate TODOs

1. **Add Frontend Authentication UI**
   - Login/Register forms
   - Server configuration page
   - Auth state in React

2. **Test End-to-End**
   - Start server
   - Build Wails app
   - Test login, add domain, notifications

3. **Production Hardening**
   - Change default JWT secret
   - Restrict CORS origins
   - Add rate limiting
   - Set up HTTPS

### Future Enhancements

1. **Web Client**
   - Standalone web app (no Wails)
   - Same React frontend
   - Browser-based access

2. **System Tray**
   - Always-running in background
   - Quick status view
   - Click to open full UI

3. **Advanced Features**
   - Email notifications
   - Slack/Discord webhooks
   - Custom alert rules
   - Uptime reports

4. **Database Options**
   - PostgreSQL support
   - MySQL support
   - Backup/restore

## Key Files Reference

| File | Purpose |
|------|---------|
| `server/main.go` | HTTP server, routes, handlers |
| `server/auth.go` | JWT authentication, bcrypt |
| `server/websocket.go` | WebSocket hub, broadcasting |
| `server/monitor.go` | Background domain checking |
| `server/database.go` | Database operations |
| `app.go` | Desktop client main app |
| `api_client.go` | HTTP client for API calls |
| `websocket_client.go` | WebSocket client for real-time updates |
| `notifier.go` | Desktop notification interface |

## Security Considerations

1. **JWT Secret**: MUST be changed in production
2. **CORS**: Restrict allowed origins in production
3. **HTTPS**: Use TLS for server (Let's Encrypt)
4. **Password Requirements**: Enforce strong passwords
5. **Rate Limiting**: Add to prevent abuse
6. **Token Expiration**: 24 hours (can be adjusted)

## Troubleshooting

### Desktop client can't connect
- Check server URL is correct
- Ensure server is running
- Check firewall rules
- Verify network connectivity

### WebSocket disconnects
- Check server logs
- Firewall may block WebSocket
- Proxy may not support WebSocket upgrade

### Notifications not working
- Check OS notification permissions
- Verify WebSocket is connected
- Check server is broadcasting updates

## Support

For issues or questions:
- Check server logs: `docker-compose logs -f`
- Check client config: `~/.config/vigil/config.json`
- Verify server health: `curl http://localhost:8080/health`
