# Vigil Server

Backend server for Vigil domain monitoring system.

## Features

- REST API for domain management
- WebSocket real-time status updates
- JWT authentication
- Background domain monitoring
- SSL certificate expiry tracking

## Quick Start

### Using Docker (Recommended)

1. Copy environment file:
```bash
cp .env.example .env
# Edit .env and change JWT_SECRET
```

2. Run with Docker Compose:
```bash
docker-compose up -d
```

Server will be available at http://localhost:8080

### Running Locally

1. Install dependencies:
```bash
go mod download
```

2. Set environment variables:
```bash
export SERVER_PORT=8080
export DB_PATH=./vigil.db
export JWT_SECRET=your-secret-key
```

3. Run the server:
```bash
go run .
```

## API Endpoints

### Authentication

- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user

### Domains (Protected)

- `GET /api/domains` - Get all domains for user
- `POST /api/domains` - Add new domain
- `PUT /api/domains/:id` - Update domain
- `DELETE /api/domains/:id` - Delete domain
- `POST /api/domains/:id/check` - Trigger immediate check
- `GET /api/domains/:id/history` - Get domain history

### WebSocket

- `GET /api/ws` - WebSocket connection for real-time updates

## Environment Variables

- `SERVER_PORT` - Server port (default: 8080)
- `DB_PATH` - SQLite database path (default: ./vigil.db)
- `JWT_SECRET` - Secret key for JWT tokens (REQUIRED in production)

## Development

Build for production:
```bash
go build -o vigil-server
```

Run tests:
```bash
go test ./...
```

## Deployment

See docker-compose.yml for production deployment configuration.

Remember to:
1. Change JWT_SECRET
2. Set up proper CORS origins
3. Use HTTPS/TLS
4. Set up firewall rules
