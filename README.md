# Chem-Factory

A modular Go REST API for a chemistry game engine — manage materials, mix them into new discoveries, track inventory, and trade on a market.

## Overview

Chem-Factory is a backend service that models a sandbox chemistry world. Players can:

- **Register and authenticate** via JWT tokens
- **Mix** two ingredients in the mixer to discover new materials
- **Track inventory** of discovered and owned materials
- **Buy and sell** materials on a shared market
- **Discover** all known materials and their mix results

The service is built with [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io), and SQLite.

## Features

- JWT-based authentication (register + login)
- Material mixing with discovery of new materials
- Per-user inventory management
- Shared market with buy/sell endpoints
- Database migrations and seeding (materials + shop materials)
- Modular architecture (domain, adapter, handler, bootstrap per feature)

## Quick start

### Prerequisites

- **Go 1.25.3+**
- No external database required (uses SQLite)

### Setup

```bash
# Clone and enter the project
git clone <repo-url> && cd Chem-Factory

# Configure environment
cp .env.example .env
# Edit .env if needed (PORT, SECRET_KEY)
```

### Migrate the database

```bash
go run main.go migrate
```

### Seed the database

```bash
go run main.go seed
```

### Start the server

```bash
go run main.go serve
```

The API is now running at `http://localhost:8090`.

### Verify

```bash
curl http://localhost:8090/api/mixer
```

Or open the examples in [api-examples/](api-examples/) using your favorite HTTP client (VS Code REST Client, HTTP Indicator, etc.).

## Configuration

Environment variables (loaded from `.env`):

| Variable     | Purpose                        | Default    | Required |
| ------------ | ------------------------------ | ---------- | -------- |
| `PORT`       | Port the HTTP server listens on | `8090`     | Yes      |
| `SECRET_KEY` | JWT signing secret             | `SecretKey`| Yes      |

## API Overview

All endpoints are under `/api`. Endpoints marked 🔒 require a valid JWT `Authorization` header.

### Auth

| Method | Endpoint              | Auth | Description              |
| ------ | --------------------- | ---- | ------------------------ |
| POST   | `/auth/register`      |      | Register a new user      |
| POST   | `/auth/login`         |      | Log in and get a JWT     |

### User 🔒

| Method | Endpoint         | Description     |
| ------ | ---------------- | --------------- |
| GET    | `/user/profile`  | Get profile     |

### Mixer 🔒

| Method | Endpoint        | Description                        |
| ------ | --------------- | ---------------------------------- |
| POST   | `/mixer`        | Mix two ingredients                |
| POST   | `/mixer/check`  | Check mix result without mixing    |
| GET    | `/mixer`        | List all known mixes               |
| PATCH  | `/mixer/new`    | Create a new material              |
| PATCH  | `/mixer`        | Pick up a discovered material      |

### Inventory 🔒

| Method | Endpoint          | Description              |
| ------ | ----------------- | ------------------------ |
| GET    | `/inventory/export` | Export inventory        |

### Market 🔒

| Method | Endpoint            | Description              |
| ------ | ------------------- | ------------------------ |
| GET    | `/market/export`    | List all market items    |
| POST   | `/market/buy`       | Buy an item from market  |
| POST   | `/market/set-for-sell` | List an item for sale  |

## Project structure

```
cmd/
  server/       HTTP server entrypoint
  migration/    Database migration runner
  seed/         Database seeder (materials, shop items)
internal/
  domain/       Domain models (user, material, inventory, market, mixer)
  gateway/http/ HTTP routing, middleware, request handling
  modules/      Feature modules (auth, user, inventory, market, mixer, material)
    auth/       Auth adapter, core, bootstrap
    user/       User adapter, handler, bootstrap
    inventory/  Inventory adapter, handler, bootstrap
    market/     Market adapter, handler, bootstrap
    mixer/      Mixer adapter, handler, bootstrap
    material/   Material adapter
pkg/
  constants/    Shared constants
  dto/          Data transfer objects
  hash/         Hashing utilities
  help/         Helper/convert utilities
  jwt/          JWT utilities
  lang/         Language utilities
  material/     Default material definitions (JSON)
  reedam/       Error/HTTP re-export helpers
utils/
  sqlite/       SQLite connection setup
api-examples/   Ready-to-use .http request files (VS Code REST Client)
docs/           Additional documentation
```

## Development

- **Run with live reload** (if [air](https://github.com/air-verse/air) is installed):

  ```bash
  air
  ```

  See [.air.toml](.air.toml) for configuration.

- **API examples**: Each folder in [api-examples/](api-examples/) contains `.http` files you can open and send directly from VS Code or similar tools.

## License

TODO: Add license
