# Moun

A privacy-first social messaging platform with end-to-end encryption using the Signal Protocol.

![Go Version](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## Features

- 🔐 **End-to-End Encryption** — Signal Protocol (X3DH + Double Ratchet)
- 📱 **Phone-Based Auth** — OTP verification, no passwords stored
- 🎫 **Invite System** — Controlled growth via invite codes
- 👥 **Social Graph** — Friend recommendations from invite tree
- ⚡ **Real-Time** — WebSocket for instant messaging & typing indicators
- 🚀 **Scalable** — Redis caching & pub/sub for horizontal scaling

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Go 1.25 |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| ORM | GORM |
| WebSocket | nhooyr/websocket |
| Auth | JWT (golang-jwt) |
| Encryption | Signal Protocol (custom Go implementation) |
| Logging | Zerolog |

## Quick Start

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) & [Docker Compose](https://docs.docker.com/compose/install/)
- [Go 1.25+](https://go.dev/dl/) (for local development)

### Run with Docker

```bash
# Clone the repository
git clone https://github.com/yourusername/moun.git
cd moun

# Start all services
docker compose up -d

# Check health
curl http://localhost:8080/health
```

### Run Locally

```bash
# Start PostgreSQL and Redis
docker compose up -d db redis

# Set environment variables
export DB_URL="postgres://moun:password@localhost:5432/moundb?sslmode=disable"
export REDIS_URL="localhost:6379"
export JWT_SECRET="your-secret-key"

# Run the API
go run cmd/api/main.go
```

### Seed Demo Data

```bash
DB_URL="postgres://moun:password@localhost:5432/moundb?sslmode=disable" go run cmd/seed/main.go
```

This creates:
- 3 demo users: `alice`, `bob`, `charlie`
- Friendships and invite codes
- Sample posts and messages

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/otp/request` | Request OTP |
| POST | `/api/v1/auth/otp/verify` | Verify OTP |
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login |

### User & Social

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/me` | Get current user |
| GET | `/api/v1/invites` | Get my invite codes |
| GET | `/api/v1/invites/tree` | Get invite tree |
| GET | `/api/v1/friends/recommendations` | Get friend suggestions |

### Messaging (E2E Encrypted)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/keys?user_id=X` | Get user's key bundle |
| POST | `/api/v1/keys/prekeys` | Upload one-time pre-keys |
| POST | `/api/v1/keys/signed` | Upload signed pre-key |
| GET | `/api/v1/messages` | Get pending messages |
| POST | `/api/v1/messages` | Send encrypted message |
| GET | `/api/v1/conversations` | List conversations |

### Feed

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/posts` | Create post |
| DELETE | `/api/v1/posts?id=X` | Delete post |
| GET | `/api/v1/feed` | Get feed |
| GET | `/api/v1/quota` | Get daily post quota |

### WebSocket

```
ws://localhost:8080/ws?token=YOUR_JWT_TOKEN
```

**Events:**
- `message.new` — New message notification
- `typing.start` / `typing.stop` — Typing indicators
- `status.online` — User online status

## Project Structure

```
moun/
├── cmd/
│   ├── api/main.go          # Application entry point
│   └── seed/main.go         # Database seeder
├── internal/
│   ├── auth/                # Authentication & crypto
│   ├── cache/               # Redis caching
│   ├── common/              # Shared utilities
│   ├── config/              # Configuration
│   ├── database/            # PostgreSQL connection
│   ├── feed/                # Posts & feed
│   ├── invite/              # Invite system
│   ├── messaging/           # E2E encrypted messaging
│   ├── models/              # Domain models
│   ├── realtime/            # WebSocket server
│   ├── server/              # HTTP handlers
│   └── signal/              # Signal Protocol implementation
├── api-collection/          # Bruno/Postman collections
├── docs/                    # Documentation
├── docker-compose.yml
├── Dockerfile
└── go.mod
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `DB_URL` | `postgres://...` | PostgreSQL connection |
| `REDIS_URL` | `localhost:6379` | Redis connection |
| `JWT_SECRET` | — | JWT signing secret |
| `PHONE_SALT` | — | Salt for phone hashing |
| `TOKEN_EXPIRY_HOURS` | `24` | JWT expiration |
| `MAX_POSTS_PER_DAY` | `2` | Daily post limit |
| `INVITES_PER_USER` | `5` | Invite codes per user |

## Security

### End-to-End Encryption

Moun uses the **Signal Protocol** for message encryption:

```
Alice                           Bob
  │                              │
  │  1. Fetch Bob's key bundle   │
  │  ─────────────────────────►  │
  │                              │
  │  2. X3DH key exchange        │
  │  (derive shared secret)      │
  │                              │
  │  3. Encrypt with Double      │
  │     Ratchet + AES-GCM        │
  │                              │
  │  4. Send encrypted payload   │
  │  ─────────────────────────►  │
  │                              │
  │     Server CANNOT decrypt    │
```

**Security Properties:**
- ✅ Forward Secrecy
- ✅ Break-in Recovery
- ✅ Deniability
- ✅ Asynchronous (works offline)

### Phone Privacy

Phone numbers are **never stored in plaintext**:
```go
phoneHash = SHA256(phone + salt)
```

### Password Security

Passwords use **Argon2id** (winner of the Password Hashing Competition):
```go
hash = Argon2id(password, salt, time=1, memory=64MB, threads=4)
```

## Testing

### API Collection

Import into [Bruno](https://www.usebruno.com/) or Postman:

```bash
# Bruno collection location
api-collection/
```

### WebSocket Testing

```bash
# Install wscat
npm install -g wscat

# Connect
wscat -c "ws://localhost:8080/ws?token=YOUR_TOKEN"

# Send typing indicator
> {"type":"typing.start","payload":{"recipient_id":2}}
```

## Development

### Build

```bash
go build -o moun cmd/api/main.go
```

### Run Tests

```bash
go test ./...
```

### Docker Build

```bash
docker compose build --no-cache api
docker compose up -d
```

## Documentation

- [Architecture Guide](docs/architecture.md) — Detailed package documentation
- [Phase 1: MVP](docs/phases/phase_1_mvp.md) — Initial features
- [Phase 2: Scaling](docs/phases/phase_2_scaling.md) — Redis & WebSocket
- [Phase 3: Microservices](docs/phases/phase_3_microservices.md) — Future plans

## Roadmap

- [x] **Phase 1**: MVP (Auth, Invites, Messaging, Feed)
- [x] **Phase 2**: Scaling (Redis, WebSocket, Real-time)
- [ ] **Phase 3**: Microservices (gRPC, Kubernetes)
- [ ] **Phase 4**: Mobile apps (iOS, Android)

## License

MIT License — see [LICENSE](LICENSE) for details.

---

<p align="center">
  Built with 🔐 privacy in mind
</p>

