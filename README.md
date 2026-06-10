# Go Hex API

A RESTful CRUD API for city management built with Go, strictly following **Hexagonal Architecture (Ports & Adapters)**.

The API validates geographic coordinates by calling the free, public **Open-Meteo API** — no API key required.

---

## Stack

| Technology         | Version          | Purpose                       |
|--------------------|------------------|-------------------------------|
| Go                 | 1.26             | Programming language          |
| PostgreSQL         | 16-alpine        | Relational database           |
| chi                | v5 (go-chi/chi/v5) | HTTP router                 |
| pgx                | v5 (jackc/pgx/v5)  | PostgreSQL driver           |
| godotenv           | latest           | Environment variable loading  |
| Docker             | 27+              | Container runtime             |
| Docker Compose     | v2               | Multi-container orchestration |

---

## Business Domain

The application manages a registry of **cities**. Each city has a name, a country code (e.g., `BR`, `US`), and geographic coordinates (latitude and longitude).

### Core Business Rules

1. **Coordinate validation via Open-Meteo** — when creating or updating a city, the API calls the Open-Meteo weather forecast endpoint. If the coordinates are valid, Open-Meteo returns weather data; if not, the API rejects the request with `422 Unprocessable Entity`.
2. **Coordinates are immutable after validation** — if a `PUT` request does not change the coordinates, no external call is made.
3. **UUID-based identity** — every city is assigned a UUID v4 primary key.
4. **Latitude range**: `-90` to `90` / **Longitude range**: `-180` to `180`.

---

## Architecture

This project follows **Hexagonal Architecture** (also known as Ports & Adapters), which enforces a strict separation of concerns and dependency direction: outer layers depend on inner layers, never the reverse.

```
┌──────────────────────────────────────────────────────────┐
│                      ADAPTERS IN                         │
│  ┌────────────────────────────────────────────────────┐  │
│  │  internal/adapters/in/http/                        │  │
│  │  router.go, city_handler.go, dto.go                │  │
│  │  (HTTP layer: routing, request/response handling)  │  │
│  └───────────────────────┬────────────────────────────┘  │
└──────────────────────────┼───────────────────────────────┘
                           │  implements
                           ▼
┌──────────────────────────────────────────────────────────┐
│                       PORTS IN                           │
│  ┌────────────────────────────────────────────────────┐  │
│  │  internal/ports/in/city_service.go                 │  │
│  │  (Interface: CityUseCase - defines use case        │  │
│  │   contract that HTTP handlers depend on)           │  │
│  └────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────┘
                           │  implements
                           ▼
┌──────────────────────────────────────────────────────────┐
│                     APPLICATION                          │
│  ┌────────────────────────────────────────────────────┐  │
│  │  internal/application/city_service.go              │  │
│  │  (Thin orchestrator: coordinates domain service    │  │
│  │   calls with port out calls. No business rules.)   │  │
│  └──────┬──────────────┬───────────────┬──────────────┘  │
│         │ depends on   │ depends on    │ depends on      │
│         ▼              ▼               ▼                 │
│  ┌──────────────┐                                     │  │
│  │   DOMAIN     │                                     │  │
│  │  ┌─────────┐ │                                     │  │
│  │  │ domain/ │ │  Pure business rules:               │  │
│  │  │ city_   │ │  coordinate range check,            │  │
│  │  │ service │ │  revalidation decision,             │  │
│  │  │ .go     │ │  city factory validations           │  │
│  │  └─────────┘ │                                     │  │
│  └──────────────┘                                     │  │
└──────┼─────────────────┼─────────────────┬────────────────┘
       │ depends on      │ depends on      │ depends on
       ▼                 ▼                 ▼
┌──────────────────────────────────────────────────────────┐
│                       PORTS OUT                          │
│  ┌──────────────────────────┐ ┌────────────────────────┐ │
│  │  ports/out/              │ │  ports/out/            │ │
│  │  city_repository.go      │ │  weather_client.go     │ │
│  │  (Interface: CRUD ops    │ │  (Interface: validate  │ │
│  │   on cities table)       │ │   geographic coords)   │ │
│  └───────────┬──────────────┘ └───────────┬────────────┘ │
└──────────────┼───────────────────────────┼──────────────┘
               │ implements                │ implements
               ▼                           ▼
┌──────────────────────────────────────────────────────────┐
│                     ADAPTERS OUT                          │
│  ┌──────────────────────────┐ ┌────────────────────────┐ │
│  │  adapters/out/postgres/  │ │  adapters/out/weather/ │ │
│  │  city_repository.go      │ │  open_meteo_client.go  │ │
│  │  (pgx queries against    │ │  (HTTP call to         │ │
│  │   cities table)          │ │   Open-Meteo API)      │ │
│  └──────────────────────────┘ └────────────────────────┘ │
└──────────────────────────────────────────────────────────┘
```

### Dependency Flow

```
cmd/api/main.go (wiring — manual DI in the composition root)
  │
  ├─► adapters/in/http       ──► ports/in  ◄── application
  ├─► application            ──► domain (business rules)
  ├─► adapters/out/postgres  ──► ports/out  ◄── application
  └─► adapters/out/weather   ──► ports/out  ◄── application
```

**Key rule**: `domain/` imports nothing from outside. `application/` depends only on `domain/` and `ports/`. All concrete implementations live in `adapters/` and are wired together in `cmd/api/main.go`.

---

## Directory Structure

```
go-hex-api/
│
├── cmd/
│   └── api/
│       └── main.go                    # Composition root: wires all dependencies manually
│
├── internal/
│   ├── domain/
│   │   ├── city.go                    # City entity struct and domain-level types
│   │   ├── errors.go                  # Domain-specific error types (e.g., ErrCityNotFound)
│   │   └── city_service.go            # Domain service: pure business rules (SRP)
│   │
│   ├── ports/
│   │   ├── in/
│   │   │   └── city_service.go        # Interface: CityUseCase (use case contract)
│   │   └── out/
│   │       ├── city_repository.go     # Interface: CityRepository (persistence contract)
│   │       └── weather_client.go      # Interface: WeatherClient (external API contract)
│   │
│   ├── application/
│   │   └── city_service.go            # Thin orchestrator: delegates rules to domain service
│   │
│   └── adapters/
│       ├── in/
│       │   └── http/
│       │       ├── router.go          # chi Router setup and middleware registration
│       │       ├── city_handler.go    # HTTP handlers (parse request, call service, write response)
│       │       └── dto.go            # Data Transfer Objects for request/response bodies
│       └── out/
│           ├── postgres/
│           │   ├── city_repository.go # pgx implementation of CityRepository interface
│           │   └── migrations/
│           │       └── 001_create_cities.sql  # Initial schema migration
│           └── weather/
│               └── open_meteo_client.go  # Open-Meteo HTTP client implementing WeatherClient
│
├── Dockerfile                         # Multi-stage build: golang:1.26-alpine → alpine:3.21
├── docker-compose.yml                 # Compose v2: api + db services with health checks
├── .env                               # Environment variables (git-ignored)
├── .env.example                       # Documented environment variable template
├── go.mod                             # Go module definition
└── go.sum                             # Dependency checksums
```

| File/Directory | Role |
|---|---|
| `cmd/api/main.go` | The single entry point. Creates all concrete implementations (repositories, clients, services, handlers), wires them together, and starts the HTTP server. This is the only place with knowledge of all packages. |
| `internal/domain/city.go` | Defines the `City` struct and any domain-level value objects. Pure Go types with no external dependencies. |
| `internal/domain/errors.go` | Custom error sentinels (e.g., `ErrCityNotFound`, `ErrInvalidCoordinates`) used across layers without leaking infrastructure details. |
| `internal/domain/city_service.go` | **Domain service** — holds pure business rules with no external dependencies: coordinate range validation (`ValidateCoordinates`), revalidation decision logic (`ShouldRevalidateCoordinates`). Follows SRP by keeping business rules out of application orchestrators. |
| `internal/ports/in/city_service.go` | The `CityUseCase` interface: `Create`, `List`, `GetByID`, `Update`, `Delete`. The HTTP handler depends on this interface, not the concrete implementation. |
| `internal/ports/out/city_repository.go` | The `CityRepository` interface: persistence operations. The application layer calls this interface; the postgres adapter implements it. |
| `internal/ports/out/weather_client.go` | The `WeatherClient` interface: validates geographic coordinates. The application layer calls this interface; the Open-Meteo adapter implements it. |
| `internal/application/city_service.go` | **Thin orchestrator** — implements `CityUseCase`. Coordinates calls between the domain service (business rules) and port out adapters (persistence, external API). Contains no business logic of its own. |
| `internal/adapters/in/http/router.go` | Sets up the chi router with routes, middleware, and subrouters. |
| `internal/adapters/in/http/city_handler.go` | HTTP handler functions. Parse JSON body/path params → call `CityUseCase` interface → marshal response. |
| `internal/adapters/in/http/dto.go` | Request and response DTOs. Decouples the HTTP contract from the domain model. |
| `internal/adapters/out/postgres/city_repository.go` | Concrete implementation of `CityRepository` using pgx. Handles SQL queries and row scanning. |
| `internal/adapters/out/postgres/migrations/001_create_cities.sql` | SQL migration that creates the `cities` table with all columns and constraints. |
| `internal/adapters/out/weather/open_meteo_client.go` | Concrete implementation of `WeatherClient`. Makes HTTP GET calls to Open-Meteo and validates the response structure. |

---

## Getting Started

### Prerequisites

- Docker 27+
- Docker Compose v2

### 1. Clone and configure

```bash
git clone <repo-url>
cd go-hex-api
cp .env.example .env
```

The default `.env.example` values work out of the box for local Docker Compose setups.

### 2. Start the services

```bash
docker compose up -d
```

This starts:
- **PostgreSQL 16** on port `5432` (with health check via `pg_isready`)
- **API** on port `8080` (waits for PostgreSQL to be healthy before starting)

### 3. Verify

```bash
curl http://localhost:8080/health
# Expected: {"status": "ok"}
```

---

## API Reference

### Health Check

```bash
curl -s http://localhost:8080/health | jq
```

**Response** `200 OK`:
```json
{"status": "ok"}
```

---

### Create a City

```bash
curl -s -X POST http://localhost:8080/cities \
  -H "Content-Type: application/json" \
  -d '{"name":"São Paulo","country":"BR","latitude":-23.5505,"longitude":-46.6333}' | jq
```

**Response** `201 Created`:
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "São Paulo",
  "country": "BR",
  "latitude": -23.5505,
  "longitude": -46.6333,
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z"
}
```

**Error** `422 Unprocessable Entity` (invalid coordinates):
```json
{"error": "invalid coordinates: location not found"}
```

**Error** `422 Unprocessable Entity` (latitude out of range):
```json
{"error": "latitude must be between -90 and 90"}
```

---

### List All Cities

```bash
curl -s http://localhost:8080/cities | jq
```

**Response** `200 OK`:
```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "name": "São Paulo",
    "country": "BR",
    "latitude": -23.5505,
    "longitude": -46.6333,
    "created_at": "2025-01-15T10:30:00Z",
    "updated_at": "2025-01-15T10:30:00Z"
  }
]
```

---

### Get City by ID

```bash
curl -s http://localhost:8080/cities/a1b2c3d4-e5f6-7890-abcd-ef1234567890 | jq
```

**Response** `200 OK`:
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "São Paulo",
  "country": "BR",
  "latitude": -23.5505,
  "longitude": -46.6333,
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z"
}
```

**Error** `404 Not Found`:
```json
{"error": "city not found"}
```

---

### Update a City

```bash
curl -s -X PUT http://localhost:8080/cities/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H "Content-Type: application/json" \
  -d '{"name":"Rio de Janeiro","country":"BR","latitude":-22.9068,"longitude":-43.1729}' | jq
```

**Response** `200 OK`:
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Rio de Janeiro",
  "country": "BR",
  "latitude": -22.9068,
  "longitude": -43.1729,
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:45:00Z"
}
```

**Note**: If the coordinates remain the same, the Open-Meteo validation is skipped. If they change, a new validation call is made.

---

### Delete a City

```bash
curl -s -X DELETE http://localhost:8080/cities/a1b2c3d4-e5f6-7890-abcd-ef1234567890
```

**Response** `204 No Content` (empty body)

**Error** `404 Not Found`:
```json
{"error": "city not found"}
```

---

## Open-Meteo Integration

The API uses the [Open-Meteo](https://open-meteo.com/) free weather forecast API to validate geographic coordinates.

### Endpoint Used

```
GET https://api.open-meteo.com/v1/forecast?latitude={lat}&longitude={lon}&current=temperature_2m
```

### When It Is Called

| Operation | Calls Open-Meteo? |
|---|---|
| `POST /cities` | Always — validates the submitted coordinates |
| `PUT /cities/{id}` | Only if the coordinates changed from the persisted values |
| `GET /cities` | Never |
| `GET /cities/{id}` | Never |
| `DELETE /cities/{id}` | Never |

### How Validation Works

1. The application layer calls the `WeatherClient` port interface with `latitude` and `longitude`.
2. The Open-Meteo adapter performs an HTTP GET to the forecast endpoint.
3. The response is inspected:
   - **HTTP 200** AND the JSON body contains `current.temperature_2m` → coordinates are valid.
   - **HTTP 200** but the body does not contain `current.temperature_2m` → coordinates are invalid (likely outside the supported geographic range).
   - **Any HTTP error** (4xx, 5xx, network failure) → treated as invalid coordinates.
4. If valid: the city is persisted. If invalid: a `422 Unprocessable Entity` error is returned to the client.

### Why This Approach?

Relying on an external authoritative source (Open-Meteo) for coordinate validation is more accurate than a simple range check. A pair like `(0, 0)` is within `[-90, 90]` / `[-180, 180]` but points to the middle of the Atlantic Ocean — Open-Meteo correctly rejects it as not being a real weather-reporting location. The range check is still performed as a pre-validation to avoid unnecessary HTTP calls for clearly out-of-range values.

---

## Environment Variables

| Variable            | Default                                             | Description                    |
|---------------------|-----------------------------------------------------|--------------------------------|
| `APP_PORT`          | `8080`                                              | HTTP server port               |
| `DATABASE_URL`      | `postgres://user:password@db:5432/hexdb?sslmode=disable` | PostgreSQL connection string   |
| `OPEN_METEO_BASE_URL` | `https://api.open-meteo.com`                      | Open-Meteo API base URL        |

---

## Design Decisions

- **Single Responsibility Principle (SRP) in use cases** — the application layer (`application/city_service.go`) is a thin orchestrator. It delegates all business rules to a domain service (`domain/city_service.go`), such as coordinate range checks and revalidation decisions. The application layer only coordinates: "given this input, which domain rules apply, which ports should I call, in what order?" This separation makes business rules testable in isolation (no mocks needed) and prevents use cases from accumulating growth that violates SRP.
- **Manual dependency injection** — no DI framework. All wiring is done in `cmd/api/main.go`, making it explicit, testable, and framework-free.
- **Port interfaces are pure Go interfaces** — no annotations, no code generation. This keeps the contracts simple and idiomatic.
- **pgx over database/sql** — pgx is a high-performance, PostgreSQL-native driver that avoids the abstraction overhead of `database/sql`.
- **chi over stdlib ServeMux** — chi provides lightweight middleware composition, route grouping, and URL parameter extraction while staying close to `net/http` conventions.
- **Multi-stage Docker build** — the final image contains only the compiled binary and CA certificates (~15 MB), not the Go toolchain or source code.
- **Health check on PostgreSQL** — Docker Compose `depends_on` with `condition: service_healthy` ensures the API only starts after the database is ready to accept connections, avoiding startup race conditions.
