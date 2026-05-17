<div align="center">

# 🔭 Gopher Uptime Monitor

### Decentralized Website Uptime Monitoring on Solana

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/doc/install)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)](LICENSE)
[![Solana](https://img.shields.io/badge/Solana-Devnet-9945FF?style=for-the-badge&logo=solana)](https://docs.solana.com/clusters)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker)](https://docs.docker.com/compose/)

A fully decentralized uptime monitoring system where distributed validator nodes perform cryptographically signed health checks, and are rewarded with on-chain SOL payments via the Solana blockchain.

</div>

---

## 📑 Table of Contents

- [Overview](#-overview)
- [System Architecture](#-system-architecture)
- [Project Structure](#-project-structure)
- [Prerequisites](#-prerequisites)
- [Installation](#-installation)
  - [Option A: Docker (Recommended)](#option-a-docker-recommended)
  - [Option B: Local Development](#option-b-local-development)
- [Environment Configuration](#-environment-configuration)
- [Solana Setup](#-solana-setup)
- [Database](#-database)
- [Running the Frontend](#-running-the-frontend)
- [API Reference](#-api-reference)
- [Make Commands](#-make-commands)
- [Scaling Validators](#-scaling-validators)
- [Troubleshooting](#-troubleshooting)
- [Security](#-security)
- [License](#-license)

---

## 🧭 Overview

Gopher Uptime is a **decentralized uptime monitoring platform** with three main actors:

| Actor | Role |
|-------|------|
| **Website Owner** | Registers websites to be monitored via the REST API / web dashboard |
| **Validator Node** | A distributed Go process that performs HTTP health checks and signs results with its Solana keypair |
| **Platform** | The API + Hub that coordinates tasks, stores results, and settles SOL payments via RabbitMQ |

**Key Features:**
- 🔐 JWT-based authentication for user accounts
- 🌐 Real-time WebSocket coordination between Hub and Validators
- ✍️ Ed25519 cryptographic signing of every health check result
- 💸 Automated Solana Devnet payouts via a RabbitMQ payout worker
- 📊 React + Recharts frontend dashboard with live latency charts
- 🐳 Fully containerized via Docker Compose with health-checked service startup

---

## 🏗️ System Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT (Browser)                         │
│                  React + Vite + TailwindCSS                     │
└───────────────────────────┬─────────────────────────────────────┘
                            │ HTTP/REST (port 8080)
                            ▼
┌───────────────────────────────────────────────────────────────┐
│                        API Server                             │
│             Gin · GORM · JWT Auth · RabbitMQ Publisher        │
│                         :8080                                 │
└────────────┬──────────────────────────┬───────────────────────┘
             │ SQL (GORM)               │ AMQP publish
             ▼                          ▼
      ┌──────────────┐          ┌──────────────────┐
      │  PostgreSQL  │◄────────►│    RabbitMQ      │
      │  :5432       │          │    :5672 / 15672  │
      └──────────────┘          └────────┬─────────┘
             ▲                           │ AMQP consume
             │ SQL (GORM)               ▼
┌────────────┴───────┐         ┌──────────────────┐
│     Hub Server     │         │   Payout Worker   │
│  WebSocket :8081   │         │  (embedded in API)│
└────────┬───────────┘         └────────┬──────────┘
         │ WebSocket                    │ Solana RPC
         ▼                              ▼
┌─────────────────────┐       ┌──────────────────┐
│  Validator Node(s)  │──────►│  Solana Devnet   │
│  Ed25519 signing    │       │  Blockchain      │
└─────────────────────┘       └──────────────────┘
```

### Component Ports

| Service | Port | Protocol |
|---------|------|----------|
| API Server | `8080` | HTTP/REST |
| Hub Server | `8081` | WebSocket |
| PostgreSQL | `5432` | TCP |
| RabbitMQ AMQP | `5672` | AMQP |
| RabbitMQ Management UI | `15672` | HTTP |

---

## 📂 Project Structure

```
decentralized-uptime-monitoring/
├── cmd/
│   ├── api/          # API server entrypoint
│   ├── hub/          # WebSocket hub entrypoint
│   └── validator/    # Validator node entrypoint
├── internal/
│   ├── config/       # App configuration loader
│   ├── database/     # GORM DB init & migrations
│   ├── handlers/
│   │   ├── user/     # Auth handlers (signup, login)
│   │   └── website/  # Website CRUD + status handlers
│   ├── middleware/   # JWT auth middleware
│   ├── models/       # GORM models (User, Website, Validator, etc.)
│   ├── services/     # Payout worker, validator service
│   └── utils/        # Shared utilities
├── web/              # React + Vite frontend
│   ├── src/
│   └── package.json
├── docs/
│   ├── api_routes.md
│   ├── user_flow.md
│   └── frontend_requirements.md
├── docker-compose.yml
├── Dockerfile          # API service image
├── Dockerfile.hub      # Hub service image
├── Dockerfile.validator# Validator image
├── Makefile
├── go.mod
└── .env.example
```

---

## ✅ Prerequisites

Before you begin, ensure you have the following installed on your system.

### Required

| Tool | Version | Install |
|------|---------|---------|
| **Git** | Any | [git-scm.com](https://git-scm.com/downloads) |
| **Go** | 1.23+ | [go.dev/dl](https://go.dev/dl/) |
| **Docker** | 24+ | [docs.docker.com/get-docker](https://docs.docker.com/get-docker/) |
| **Docker Compose** | v2+ | Bundled with Docker Desktop |
| **Node.js** | 18+ | [nodejs.org](https://nodejs.org/) |
| **Bun** *(or npm)* | 1.1+ | [bun.sh](https://bun.sh/) |

### Optional (for Solana key generation)

| Tool | Purpose | Install |
|------|---------|---------|
| **Solana CLI** | Generate validator / platform keypairs | [docs.solana.com/cli/install](https://docs.solana.com/cli/install-solana-cli-tools) |

### Verify Your Setup

```bash
go version        # go version go1.23.x ...
docker --version  # Docker version 24.x.x ...
docker compose version  # Docker Compose version v2.x.x
node --version    # v18.x.x or higher
bun --version     # 1.x.x  (or use: npm --version)
```

---

## 🚀 Installation

### Step 1 — Clone the Repository

```bash
git clone https://github.com/datmedevil17/decentralized-uptime-monitoring.git
cd decentralized-uptime-monitoring
```

---

### Step 2 — Configure Environment Variables

Copy the example environment file and fill in your values:

```bash
cp .env.example .env
```

Open `.env` in your editor:

```bash
# ─── Database ────────────────────────────────────────────────────
DATABASE_URL=postgresql://uptime_user:uptime_password@localhost:5432/uptime_db?sslmode=disable

# ─── RabbitMQ ────────────────────────────────────────────────────
RABBITMQ_URL=amqp://admin:admin123@localhost:5672/

# ─── Solana ──────────────────────────────────────────────────────
# The platform's hot wallet that signs and sends SOL to validators.
# See the "Solana Setup" section below to generate this key.
PLATFORM_PRIVATE_KEY=your_base58_encoded_solana_private_key
SOLANA_RPC_URL=https://api.devnet.solana.com

# ─── JWT ─────────────────────────────────────────────────────────
# A secret string used to sign JWTs (use a long random string)
JWT_PUBLIC_KEY=your_jwt_secret_here

# ─── Server ──────────────────────────────────────────────────────
PORT=8080
HUB_URL=ws://localhost:8081

# ─── Validator ───────────────────────────────────────────────────
# Each validator node needs its own Solana keypair.
# See the "Solana Setup" section below.
PRIVATE_KEY=validator_solana_private_key_base58
```

> **Note**: When using Docker Compose, the `DATABASE_URL` and `RABBITMQ_URL` hostnames change from `localhost` → `postgres` and `rabbitmq` respectively. This is handled automatically by the compose file.

---

### Option A: Docker (Recommended)

This runs the entire stack — PostgreSQL, RabbitMQ, API, Hub, and Validator — in isolated containers.

#### Step 3A — Build & Start All Services

```bash
make docker-up
```

This is equivalent to `docker-compose up -d` and will:
1. Pull `postgres:15-alpine` and `rabbitmq:3.12-management-alpine` images
2. Build Go binaries inside multi-stage Docker images for `api`, `hub`, and `validator`
3. Start all containers with health checks (API and Hub wait for Postgres/RabbitMQ to be healthy)

#### Step 4A — Verify All Services Are Running

```bash
docker-compose ps
```

Expected output:
```
NAME               IMAGE              STATUS          PORTS
uptime_api         uptime-api         Up (healthy)    0.0.0.0:8080->8080/tcp
uptime_hub         uptime-hub         Up              0.0.0.0:8081->8081/tcp
uptime_postgres    postgres:15-alpine Up (healthy)    0.0.0.0:5432->5432/tcp
uptime_rabbitmq    rabbitmq:3.12-...  Up (healthy)    0.0.0.0:5672->5672/tcp, 0.0.0.0:15672->15672/tcp
```

#### Step 5A — Check Logs

```bash
# Tail all service logs
make docker-logs

# Tail a specific service
docker-compose logs -f api
docker-compose logs -f hub
docker-compose logs -f validator
```

#### Step 6A — Test the API

```bash
curl http://localhost:8080/health
# Expected: {"status":"ok","service":"uptime-monitor-api"}
```

---

### Option B: Local Development

Run each service in a separate terminal for faster iteration and easier debugging.

#### Step 3B — Install Go Dependencies

```bash
make install
```

This runs `go mod download && go mod tidy`.

#### Step 4B — Start Infrastructure Services (Docker)

Start only the database and message broker (you'll run the Go services natively):

```bash
make db-up
# Equivalent to: docker compose up -d postgres rabbitmq
```

Wait ~10 seconds for Postgres and RabbitMQ to initialize, then verify:

```bash
docker-compose ps postgres rabbitmq
```

#### Step 5B — Run Each Service Locally

Open four separate terminal windows/tabs:

**Terminal 1 — Hub Server** *(start this first)*
```bash
make run-hub
# Listens on ws://localhost:8081
```

**Terminal 2 — API Server**
```bash
make run-api
# Listens on http://localhost:8080
# Auto-runs GORM migrations on startup
```

**Terminal 3 — Validator Node**
```bash
# Pass the validator's base58 Solana private key
VALIDATOR_PRIVATE_KEY=<your_key_here> make run-validator
# Connects to ws://localhost:8081
```

**Terminal 4 — Frontend (optional)**
```bash
cd web
bun install    # or: npm install
bun run dev    # or: npm run dev
# Opens at http://localhost:5173
```

#### Step 6B — Build Native Binaries (optional)

```bash
make build
# Produces: ./bin/api, ./bin/hub, ./bin/validator
```

Run binaries directly:

```bash
./bin/api
./bin/hub
PRIVATE_KEY=<your_key> ./bin/validator
```

---

## 🔑 Environment Configuration

Full reference of all environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | ✅ | — | PostgreSQL connection string |
| `RABBITMQ_URL` | ✅ | — | RabbitMQ AMQP connection string |
| `PLATFORM_PRIVATE_KEY` | ✅ | — | Platform's Solana wallet (base58) used to pay validators |
| `SOLANA_RPC_URL` | ❌ | `https://api.devnet.solana.com` | Solana RPC endpoint used for network status checks |
| `JWT_PUBLIC_KEY` | ✅ | — | Secret key for signing/verifying JWT tokens |
| `PORT` | ❌ | `8080` | HTTP port for the API server |
| `HUB_URL` | ❌ | `ws://localhost:8081` | WebSocket address validators connect to |
| `PRIVATE_KEY` | ✅ (validator) | — | Individual validator's Solana private key (base58) |

---

## ⛓️ Solana Setup

The platform and each validator need a Solana keypair. All operations run on **Devnet** — no real SOL is required.

### Generate the Platform Wallet

This is the wallet the platform uses to send SOL to validators.

```bash
# Using the Makefile shortcut
make generate-keypair

# Or manually
solana-keygen new --outfile platform-keypair.json --no-bip39-passphrase
```

Extract the base58 private key to put into `PLATFORM_PRIVATE_KEY`:

```bash
# View the base58 private key (this is what goes in .env)
cat platform-keypair.json
# The output is a JSON array of bytes — convert to base58:
solana-keygen pubkey platform-keypair.json   # shows public key

# For the private key in base58, use solana CLI:
solana config set --keypair platform-keypair.json
solana address    # verify your public key
```

> **Easiest approach**: Use the [Phantom Wallet](https://phantom.app/) browser extension to generate a new Devnet wallet, then export the private key from **Settings → Export Private Key**.

### Generate a Validator Wallet

Each validator node needs its own unique keypair:

```bash
solana-keygen new --outfile validator-keypair.json --no-bip39-passphrase
```

Copy the private key into the `PRIVATE_KEY` variable (for local dev) or `VALIDATOR_PRIVATE_KEY` (for Docker Compose).

### Fund with Devnet SOL

The **platform wallet** needs SOL to pay validators. Airdrop free Devnet SOL:

```bash
# Set CLI to Devnet
solana config set --url devnet

# Airdrop 2 SOL to the platform wallet
solana airdrop 2 <platform_public_key>

# Verify balance
solana balance <platform_public_key>
```

Alternatively, use the [Solana Devnet Faucet](https://faucet.solana.com/).

---

## 🗄️ Database

The project uses **PostgreSQL 15** with **GORM** for ORM and automatic migrations.

### Schema

Migrations run **automatically on API server startup**. The following tables are created:

| Table | Description |
|-------|-------------|
| `User` | Platform user accounts (email + hashed password) |
| `Website` | Websites registered for monitoring |
| `Validator` | Registered validator nodes (identified by Solana public key) |
| `WebsiteTick` | Individual health check results (status + latency) |
| `PayoutTransaction` | Solana payout transaction history |

### Access the Database Shell

```bash
make db-shell
# Opens: psql -U uptime_user -d uptime_db

# Useful queries:
\dt                          -- list all tables
SELECT * FROM "Website";     -- view monitored sites
SELECT * FROM "WebsiteTick" ORDER BY "CreatedAt" DESC LIMIT 20;
SELECT * FROM "PayoutTransaction";
```

---

## 🖥️ Running the Frontend

The web dashboard is a **React 19 + Vite + TailwindCSS** application located in the `web/` directory.

### Setup

```bash
cd web

# Install dependencies (using Bun — recommended)
bun install

# Or using npm
npm install
```

### Development Server

```bash
bun run dev
# App available at http://localhost:5173
```

### Build for Production

```bash
bun run build
# Output in web/dist/
```

### Frontend Tech Stack

| Library | Version | Purpose |
|---------|---------|---------|
| React | 19 | UI framework |
| Vite | 7 | Build tool |
| TailwindCSS | 3.4 | Utility-first styling |
| Radix UI | Latest | Accessible component primitives |
| TanStack Query | 5 | Server state management |
| React Router | 7 | Client-side routing |
| Recharts | 3 | Latency & uptime charts |
| Axios | 1.x | HTTP client |
| React Hook Form + Zod | Latest | Form validation |

### Frontend Environment

Create `web/.env.local` if you need to override the API base URL:

```bash
VITE_API_BASE_URL=http://localhost:8080
```

---

## 📡 API Reference

**Base URL**: `http://localhost:8080`

All authenticated endpoints require the header:
```
Authorization: Bearer <jwt_token>
```

---

### Authentication

#### `POST /api/v1/auth/signup`
Create a new user account.

**Request:**
```json
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```
**Response `201`:**
```json
{
  "token": "eyJhbG...",
  "user": { "id": "uuid...", "email": "user@example.com" }
}
```

#### `POST /api/v1/auth/login`
Authenticate and receive a JWT.

**Request:**
```json
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```
**Response `200`:**
```json
{
  "token": "eyJhbG...",
  "user": { "id": "uuid...", "email": "user@example.com" }
}
```

---

### Website Management *(Authenticated)*

#### `POST /api/v1/website`
Register a website for monitoring.
```json
{ "url": "https://example.com" }
```

#### `GET /api/v1/websites`
List all websites for the authenticated user, with recent tick history.

#### `GET /api/v1/website/status?websiteId=<uuid>`
Get detailed status and latency history for a specific website.

#### `DELETE /api/v1/website`
Soft-delete (disable) a monitored website.
```json
{ "websiteId": "uuid..." }
```

---

### Validator & Payouts

#### `GET /api/v1/network/latest-blockhash`
Fetch the latest finalized Solana Devnet blockhash.

**Response `200`:**
```json
{
  "blockhash": "5K7mVwYp8pJc4f2q6XGkz9nQ1b3sD8rT6uH2mL4aP9xC",
  "slot": 12345678,
  "cluster": "devnet"
}
```

#### `GET /api/v1/validator/:validatorId/balance`
Get a validator's current pending payout balance.

**Response `200`:**
```json
{
  "validator_id": "...",
  "pending_payouts": 5000000000,
  "pending_payouts_sol": 5.0
}
```

#### `POST /api/v1/payout/:validatorId`
Queue a SOL payout for accumulated validator rewards.

**Response `200`:**
```json
{
  "status": "queued",
  "amount": 500.00
}
```

---

### Health

#### `GET /health`
```json
{ "status": "ok", "service": "uptime-monitor-api" }
```

---

## 🛠️ Make Commands

```bash
make help             # Show all available commands
make install          # Download & tidy Go modules
make build            # Compile all three binaries to ./bin/
make run-api          # Run API server (go run)
make run-hub          # Run Hub server (go run)
make run-validator    # Run Validator (pass VALIDATOR_PRIVATE_KEY=<key>)
make test             # Run all tests with coverage
make clean            # Remove ./bin/ and clean build cache
make docker-up        # docker-compose up -d (all services)
make docker-down      # docker-compose down
make docker-logs      # docker-compose logs -f
make docker-rebuild   # Full rebuild: down → build --no-cache → up
make db-up            # Start only postgres + rabbitmq
make db-down          # Stop only postgres + rabbitmq
make db-shell         # Open psql shell in running postgres container
make generate-keypair # Generate a new Solana keypair
```

---

## 📈 Scaling Validators

Validators are stateless and can be scaled horizontally.

### With Docker Compose

```bash
# Run 5 validator replicas
docker-compose up -d --scale validator=5

# Verify
docker-compose ps | grep validator
```

> Note: All validator replicas use the same `VALIDATOR_PRIVATE_KEY` from your `.env`. For production, each validator should have a unique keypair. Create separate compose profiles or pass different keys via environment injection.

### Rebuild After Code Changes

```bash
make docker-rebuild
```

---

## 🧪 Testing

```bash
# Run all tests with verbose output and coverage
make test

# Run tests for a specific package
go test -v ./internal/handlers/...
go test -v ./internal/services/...
```

---

## 🔍 Troubleshooting

### API fails to start — "connection refused" to Postgres/RabbitMQ

Docker services depend on health checks. Wait ~15–30 seconds after `make docker-up` for infrastructure to become healthy.

```bash
# Watch health status
watch docker-compose ps
```

If running locally, ensure `make db-up` completed before starting API/Hub:

```bash
docker-compose ps postgres rabbitmq  # Both should show "healthy"
```

---

### Validator can't connect to Hub

Verify the Hub is running and `HUB_URL` matches:
- **Local dev**: `ws://localhost:8081`
- **Docker Compose**: `ws://hub:8081` (internal network, set automatically)

```bash
# Check hub logs
docker-compose logs -f hub
```

---

### RabbitMQ Management UI

Access the RabbitMQ admin panel to inspect queues and messages:

```
URL:      http://localhost:15672
Username: admin
Password: admin123
```

---

### Go module issues

```bash
go env GOPATH     # Verify GOPATH is set
make clean        # Clean build cache
make install      # Re-download dependencies
```

---

### JWT errors (`invalid token`)

Ensure `JWT_PUBLIC_KEY` is set consistently in your `.env`. This value is used to both sign tokens at login and verify them on protected routes.

---

### Solana payout failures

1. Ensure `PLATFORM_PRIVATE_KEY` is a valid base58-encoded Solana private key.
2. The platform wallet must have sufficient Devnet SOL. Run:
   ```bash
   solana airdrop 2 <platform_public_key> --url devnet
   ```
3. Check payout worker logs:
   ```bash
   docker-compose logs -f api | grep payout
   ```

---

## 🔒 Security

| Mechanism | Details |
|-----------|---------|
| **JWT Auth** | All user-facing API routes require a valid JWT (`Authorization: Bearer`) |
| **Password Hashing** | Passwords are hashed before storage |
| **Ed25519 Signing** | Validators sign every health check result with their Solana private key; the Hub verifies each signature before persisting |
| **DB Row Locking** | `SELECT FOR UPDATE` is used during payout processing to prevent double-spend |
| **Transaction Safety** | Payout records transition through `pending → processing → completed/failed` atomically |
| **CORS** | Configured via `gin-contrib/cors` for frontend origin whitelisting |

> ⚠️ **Production Warning**: The default `RABBITMQ_DEFAULT_PASS`, `POSTGRES_PASSWORD`, and `JWT_PUBLIC_KEY` values in `.env.example` are for development only. **Always use strong, unique secrets in production.**

---

## 📝 License

This project is licensed under the **MIT License**. See [LICENSE](LICENSE) for details.

---

<div align="center">

Built with ❤️ using Go · Solana · React · Docker

</div>
