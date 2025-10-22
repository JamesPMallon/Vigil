# Vigil - Quick Start Guide

## What Changed?

Your Vigil app has been transformed from a standalone desktop app into a **hybrid client-server architecture**:

- **Server**: Runs on a server/VPS and does all the domain monitoring
- **Desktop Client**: Connects to the server and shows notifications

## Step 1: Start the Server

### Option A: Using Docker (Easiest)

```bash
cd server
docker-compose up -d
```

Server will be running at `http://localhost:8080`

### Option B: Run Locally

```bash
cd server
export JWT_SECRET="change-this-to-something-random"
go run .
```

## Step 2: Update Desktop Client (Future)

**NOTE**: The Wails desktop client needs the frontend updated to include login/register UI. This is currently TODO.

For now, you can:

1. Test the server directly with curl:

```bash
# Register a user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Login (save the token)
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Add a domain (replace TOKEN with your JWT token)
curl -X POST http://localhost:8080/api/domains \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer TOKEN" \
  -d '{"domain":"example.com","checkInterval":300}'

# Get domains
curl -X GET http://localhost:8080/api/domains \
  -H "Authorization: Bearer TOKEN"
```

## Step 3: Build Desktop Client (When Frontend is Ready)

```bash
# Install dependencies
cd frontend
npm install
cd ..

# Build Wails app
wails build
```

The built app will be in `build/bin/`

## Architecture Summary

### What the Server Does:
- ✅ Stores all domains in database
- ✅ Monitors domains every 10 seconds
- ✅ Checks HTTP status and SSL certificates
- ✅ Provides REST API for domain management
- ✅ Broadcasts real-time updates via WebSocket
- ✅ Multi-user support with authentication

### What the Desktop Client Does:
- ✅ Connects to your server
- ✅ Displays domain status
- ✅ Shows native desktop notifications when:
  - Domain goes down
  - Domain comes back up
  - SSL certificate expiring (30, 7, 1 day warnings)
- ✅ Runs in background
- ❌ Does NOT check domains (server does this)
- ❌ Does NOT store data locally (server has it)

## Deployment Guide

### Server Deployment

#### Deploy to DigitalOcean/AWS/etc:

1. Create a VPS (Ubuntu recommended)
2. Install Docker:
```bash
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh
```

3. Clone your code:
```bash
git clone <your-repo>
cd Vigil/server
```

4. Set environment variables:
```bash
# Create .env file
cat > .env << EOF
SERVER_PORT=8080
DB_PATH=/data/vigil.db
JWT_SECRET=$(openssl rand -base64 32)
EOF
```

5. Start server:
```bash
docker-compose up -d
```

6. Set up reverse proxy (Nginx/Caddy) with SSL

### Desktop Client Distribution

Once the frontend auth UI is added:

1. Build for all platforms:
```bash
wails build -platform windows/amd64
wails build -platform darwin/universal
wails build -platform linux/amd64
```

2. Distribute executables to users

3. Users install and configure:
   - Enter server URL: `https://vigil.yourdomain.com`
   - Register/Login
   - Start monitoring!

## What's Left To Do

### Priority 1: Frontend Authentication UI

The desktop client needs a login/register screen. Currently the frontend at `frontend/src/App.jsx` expects to call Wails methods directly, but needs to:

1. Add login/register forms
2. Add server URL configuration
3. Handle authentication state
4. Update to call the new App methods:
   - `Login(email, password)`
   - `Register(email, password)`
   - `SetServerURL(url)`
   - `GetConfig()`
   - `IsAuthenticated()`

### Priority 2: System Tray Support

Add system tray integration so the app runs in the background:
- Tray icon with status
- Right-click menu
- Minimize to tray
- Show notifications from tray

### Priority 3: Production Hardening

Before deploying to production:
- [ ] Change JWT_SECRET to something random
- [ ] Set up HTTPS with Let's Encrypt
- [ ] Restrict CORS to your domain only
- [ ] Add rate limiting
- [ ] Set up backups for database

## Testing Checklist

- [ ] Start server
- [ ] Server health check returns OK: `curl http://localhost:8080/health`
- [ ] Can register user via API
- [ ] Can login and get JWT token
- [ ] Can add domain with token
- [ ] Server checks domain and stores status
- [ ] Can retrieve domains via API
- [ ] WebSocket connection works
- [ ] Desktop client can connect (when UI added)
- [ ] Desktop notifications appear

## File Structure

```
Vigil/
├── server/              ← NEW: Server application
│   ├── main.go         ← HTTP server
│   ├── auth.go         ← Authentication
│   ├── database.go     ← Database operations
│   ├── monitor.go      ← Background checking
│   ├── websocket.go    ← Real-time updates
│   └── Dockerfile      ← Container config
│
├── app.go              ← MODIFIED: Now API client
├── api_client.go       ← NEW: HTTP client
├── websocket_client.go ← NEW: WebSocket client
├── types.go            ← NEW: Shared types
│
├── frontend/           ← TODO: Add auth UI
│   └── src/App.jsx
│
└── (old files - can be removed)
    ├── database.go     ← Replaced by server/database.go
    ├── monitor.go      ← Replaced by server/monitor.go
    └── schema.sql      ← Replaced by server/schema.sql
```

## Environment Variables

### Server (.env)
```bash
SERVER_PORT=8080
DB_PATH=./vigil.db
JWT_SECRET=your-super-secret-key-here
```

### Desktop Client
Stored automatically in:
- Windows: `%APPDATA%\vigil\config.json`
- macOS: `~/Library/Application Support/vigil/config.json`
- Linux: `~/.config/vigil/config.json`

## Troubleshooting

### Server won't start
```bash
# Check if port is in use
lsof -i :8080

# Check server logs
docker-compose logs -f
```

### Can't connect to server
- Verify server is running: `curl http://localhost:8080/health`
- Check firewall rules
- Ensure port 8080 is open

### No notifications showing
- Check OS notification permissions
- Verify WebSocket is connected
- Check server is broadcasting: look for "Client connected" in logs

## Next Steps

1. **Add frontend authentication UI** - Priority 1
2. **Test full end-to-end flow**
3. **Deploy server to production**
4. **Build and distribute desktop clients**
5. **Add system tray support**
6. **Consider web-only client** for browser access

## Support

See `ARCHITECTURE.md` for detailed documentation on how everything works.

For development:
- Server API runs on `http://localhost:8080`
- Frontend dev server: `cd frontend && npm run dev`
- Wails dev mode: `wails dev`

## Quick Commands Reference

```bash
# Server
cd server
go run .                    # Run server
go test ./...              # Run tests
docker-compose up -d       # Start with Docker

# Desktop Client
wails dev                  # Development mode
wails build                # Build for production
wails build -debug         # Build with debug info

# Frontend only
cd frontend
npm install
npm run dev                # Development
npm run build              # Production build
```
