# Fraud Rules Management API

A small backend service in **Go (Gin + pgx, no ORM)** with **PostgreSQL**.
It manages fraud rules (`tb_fraud_rules`) through list, get, create and update APIs.

## Features

- List rules with filters (`status`, `rule_type`) and pagination, sorted by priority
- Get, create and update a rule (no delete: rules are set to `INACTIVE`)
- Input validation and duplicate `rule_code` check (409)
- Same response shape for every call: `{ "code", "message", "data" }`
- Config from environment variables, DB connection check at start-up

## Quick start

### Option A: Docker (one command)

```bash
docker compose up --build
```

API runs on `http://localhost:8080`. SQL files in `migration/` run automatically the first time the database is created.
To reset the data: `docker compose down -v`.

### Option B: run Go locally

Needs Go and Docker (for PostgreSQL).

```bash
# 1. start PostgreSQL
docker run -d --name fdm-pg -p 5432:5432 \
  -e POSTGRES_USER=fdm -e POSTGRES_PASSWORD=fdm123 -e POSTGRES_DB=fdm postgres:16

# 2. create tables and seed data
docker exec -i fdm-pg psql -U fdm -d fdm < migration/001_init.sql
docker exec -i fdm-pg psql -U fdm -d fdm < migration/002_seed.sql

# 3. configure and run
cp .env.example .env
go mod tidy
go run ./cmd/server
```

Check it works:

```bash
curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/api/fraud-rules
```



## Configuration

All settings are environment variables.

| Variable | Default | Notes |
|---|---|---|
| `DB_PASSWORD` | none | **required** |
| `DB_HOST` / `DB_PORT` | `localhost` / `5432` | inside Docker, use host `db` |
| `DB_USER` / `DB_NAME` | `fdm` / `fdm` | |
| `DB_SSLMODE` | `disable` | |
| `SERVER_PORT` | `8080` | |

## API

| Method | URL | Purpose |
|---|---|---|
| GET | `/api/fraud-rules` | List rules (filter + pagination) |
| GET | `/api/fraud-rules/{id}` | Get one rule |
| POST | `/api/fraud-rules` | Create a rule |
| PUT | `/api/fraud-rules/{id}` | Update a rule |
| GET | `/healthz` | Health check |


## Project layout

```text
fraud_rule_management_api/
├── cmd/
│   └── server/            # start-up: config -> DB pool -> wiring -> HTTP server
├── internal/
│   ├── router/            # all URLs in one file
│   ├── handler/           # HTTP layer: parse request, call service, write JSON
│   ├── service/           # business logic, defaults, error mapping
│   ├── validation/        # validation rules
│   ├── repository/        # SQL with pgx (parameterized queries only)
│   ├── model/             # shared types
│   ├── apperror/          # standard error codes
│   └── config/            # environment-variable configuration
├── migration/             # SQL files: tables, seed data
├── sql/                   # SQL check scripts
├── docker-compose.yml
├── dockerfile
├── go.mod
└── go.sum
```

Request flow: `router -> handler -> service -> repository -> PostgreSQL`


## Testing all endpoints with curl
 
Ten commands cover every endpoint and every error case. Start the server first (`docker compose up --build` or `go run ./cmd/server`). `-i` shows the HTTP status line. In the PUT commands, use the `rule_id` from your own POST response.
 
| Category | Command | Expected status | Expected code |
|---|---|---|---|
| Read | A1. List all rules | 200 | `00` |
| Read | A2. List with filters | 200 | `00` |
| Read | A3. Get one rule | 200 | `00` |
| Read | A4. Get a missing rule | 404 | `02` |
| Create | B1. Create a rule | 201 | `00` |
| Create | B2. Create the same `rule_code` again | 409 | `03` |
| Create | B3. Create with invalid data | 400 | `01` |
| Update | C1. Update fields and status | 200 | `00` |
| Update | C2. Change `rule_code` | 400 | `01` |
| Update | C3. Update a missing rule | 404 | `02` |
 
### A. Read (GET)
 
```bash
curl -i localhost:8080/api/fraud-rules                                              # A1
curl -i "localhost:8080/api/fraud-rules?status=ACTIVE&rule_type=VELOCITY"           # A2
curl -i localhost:8080/api/fraud-rules/1                                            # A3
curl -i localhost:8080/api/fraud-rules/99999                                        # A4
```
 
### B. Create (POST)
 
```bash
# B1: valid rule
curl -i -X POST localhost:8080/api/fraud-rules -H "Content-Type: application/json" -d '{
  "rule_code": "VEL_TEST_01",
  "rule_name": "Max 5 transactions in 10 minutes",
  "rule_type": "VELOCITY",
  "threshold_value": 5,
  "time_window_min": 10,
  "action": "REVIEW",
  "priority": 20,
  "created_by": "hari"
}'
 
# B2: run B1 again -> duplicate rule_code
 
# B3: VELOCITY without time_window_min
curl -i -X POST localhost:8080/api/fraud-rules -H "Content-Type: application/json" -d '{
  "rule_code": "BAD_01", "rule_name": "x", "rule_type": "VELOCITY",
  "threshold_value": 5, "action": "REVIEW", "created_by": "hari"
}'
```
 
### C. Update (PUT)
 
```bash
# C1: change fields and switch status
curl -i -X PUT localhost:8080/api/fraud-rules/1 -H "Content-Type: application/json" -d '{
  "rule_name": "Max 8 transactions in 15 minutes",
  "rule_type": "VELOCITY",
  "threshold_value": 8,
  "time_window_min": 15,
  "action": "REJECT",
  "status": "INACTIVE",
  "updated_by": "alice"
}'
 
# C2: try to change rule_code (same body as C1 plus this field)
curl -i -X PUT localhost:8080/api/fraud-rules/1 -H "Content-Type: application/json" -d '{
  "rule_code": "HACKED", "rule_name": "x", "rule_type": "VELOCITY",
  "threshold_value": 8, "time_window_min": 15, "action": "REJECT", "updated_by": "alice"
}'
 
# C3: id that does not exist
curl -i -X PUT localhost:8080/api/fraud-rules/99999 -H "Content-Type: application/json" -d '{
  "rule_name": "x", "rule_type": "VELOCITY", "threshold_value": 8,
  "time_window_min": 15, "action": "REJECT", "updated_by": "alice"
}'
```
