# GovWallet Gift Redemption System

A CLI tool built in Go for managing Christmas gift redemptions across teams.

## Overview

Each team sends one representative to redeem their gift. The representative shows their staff pass at the counter. The system:

1. Looks up the staff pass ID to identify their team
2. Verifies whether the team has already redeemed their gift
3. Records the redemption if the team is eligible, or rejects it otherwise

## Architecture

```
govwallet-assignment/
├── cmd/cli/             # CLI entrypoint
├── internal/
│   ├── apperrors/       # Sentinel error types
│   ├── models/          # Domain models (StaffMapping, Redemption)
│   ├── repository/      # Data access layer
│   │   ├── staff_repository.go       # Reads CSV staff→team mapping into memory
│   │   └── redemption_repository.go  # In-memory store backed by a JSON file
│   └── service/         # Business logic
├── data/
│   └── staff-id-to-team-mapping.csv  # Staff pass ID to team mapping
├── Dockerfile
└── Makefile
```

### Design Decisions

**Staff mapping** — loaded once at startup from a CSV file into an in-memory map. Lookups are O(1) and the data is read-only at runtime.

**Redemption storage** — an in-memory map protected by a `sync.RWMutex`, flushed to a JSON file on every write. This gives fast lookups during runtime while persisting records across restarts without requiring an external database.

**Layered architecture** — `repository` → `service` → `CLI`. Each layer depends only on interfaces, making every layer independently unit-testable with mock implementations.

**Sentinel errors** — `ErrStaffNotFound` and `ErrTeamAlreadyRedeemed` are wrapped with `%w` so callers can use `errors.Is` for precise error handling.

### Assumptions

- A staff pass ID belongs to exactly one team (as guaranteed by the CSV).
- Each team is entitled to exactly one redemption; subsequent attempts are rejected.
- The staff mapping CSV does not change while the program is running.
- `redemptions.json` is created automatically on the first redemption if it does not exist.

## Running Locally

### Prerequisites

- [Go 1.25+](https://go.dev/dl/)

### Setup

```bash
git clone https://github.com/kaichewy/govwallet-assignment.git
cd govwallet-assignment
```

### Commands

```bash
# Look up which team a staff pass belongs to
go run ./cmd/cli lookup <staff_pass_id>

# Check if a team is eligible to redeem
go run ./cmd/cli check <team_name>

# Redeem a gift
go run ./cmd/cli redeem <staff_pass_id>
```

### Example

```bash
$ go run ./cmd/cli lookup STAFF_H123804820G
Staff pass STAFF_H123804820G belongs to team: TEAM_A

$ go run ./cmd/cli check TEAM_A
Team TEAM_A is eligible to redeem their gift.

$ go run ./cmd/cli redeem STAFF_H123804820G
Success! Team TEAM_A redeemed their gift at 2025-12-25 09:00:00.

$ go run ./cmd/cli redeem STAFF_H246801002I
Redemption rejected: team has already redeemed their gift: TEAM_A
```

### Custom file paths

```bash
go run ./cmd/cli -staff-file path/to/mapping.csv -redemption-file path/to/redemptions.json lookup STAFF_001
```

### Using Make

```bash
make build    # compile binary
make test     # run all tests
make clean    # remove binary and redemption data
```

### Running Tests

```bash
go test ./... -v
```

## Running with Docker

```bash
# Build the image
docker build -t govwallet .

# Run commands
docker run govwallet lookup STAFF_H123804820G
docker run govwallet check TEAM_A
docker run govwallet redeem STAFF_H123804820G
```

To persist redemption data across runs, mount a volume:

```bash
docker run -v $(pwd)/data:/app/data govwallet redeem STAFF_H123804820G
```
