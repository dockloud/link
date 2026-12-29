# Link Service

A Go microservice responsible for creating and managing shareable links to documents in the Dockloud platform.

The service provides token-based access to documents with configurable permissions, expiration times, and revocation support. It communicates with the Document service over gRPC to perform document operations on behalf of link holders.

## Features

- Create shareable links for documents.
- Configure individual permissions for each link:
  - Read access.
  - Write access.
  - Delete access.
- Set an optional expiration time for links.
- Revoke existing links.
- Retrieve links created by a user.
- Access documents through link tokens without requiring the link holder to authenticate with a user account.
- Validate link permissions and state before performing document operations.
- Cache link data in Redis.
- Authenticate inter-service communication using HMAC-SHA256.

## Architecture

The service follows a layered architecture, separating transport, application logic, domain models, and infrastructure.

```text
cmd/
├── app/          # Application entry point
└── migrate/      # Database migration CLI

internal/
├── domain/
│   └── link/     # Link entity and domain rules
├── usecase/
│   └── link/     # Application logic
├── transport/
│   └── grpc/     # gRPC server and Document client
└── infrastructure/
    ├── link/     # Link repository
    ├── cache/    # Redis integration
    ├── database/ # PostgreSQL integration
    └── config/   # Configuration loading
```

### Link access flow

When a client accesses a document through a link:

1. The service retrieves the link using its token.
2. It checks whether the link has expired or been revoked.
3. It verifies that the requested operation is allowed by the link's permissions.
4. If the operation is permitted, the service forwards the request to the Document service using its internal gRPC API.

The link token acts as a bearer credential: possession of a valid token grants the permissions associated with that link.

### Inter-service authentication

All incoming gRPC requests, except health checks, are protected by the shared `service-auth` library.

Requests to the Document service are also authenticated using the same mechanism. The Link service uses its own service credentials when calling internal Document API methods.

User identity is propagated through gRPC metadata using the shared `user-auth` library.

## Tech Stack

- **Go** — primary programming language.
- **gRPC / Protocol Buffers** — inter-service communication.
- **PostgreSQL** — persistent link storage.
- **Redis** — link caching.
- **Goose** — database migrations.
- **Docker** — containerization.
- **service-auth** — HMAC-SHA256 inter-service authentication.
- **user-auth** — user identity propagation and JWT-related utilities.
- **config** — shared configuration and secret handling.

## Getting Started

### Requirements

- Go 1.27+
- PostgreSQL
- Redis

### Build

```bash
go build ./cmd/app
```

### Run tests

```bash
go test ./...
```

### Database migrations

The project includes a migration CLI:

```bash
# Apply migrations
go run ./cmd/migrate up

# Roll back migrations
go run ./cmd/migrate down

# Check migration status
go run ./cmd/migrate status
```

## Configuration

The service loads its configuration from a YAML file and obtains sensitive values through Docker secrets.

The configuration includes:

- Service identity and network settings.
- PostgreSQL connection parameters.
- Redis connection URL.
- Document service endpoint.
- Inter-service authentication credentials.

The following secrets are expected:

| Secret | Description |
| --- | --- |
| `link_db_password` | PostgreSQL password |
| `link_jwt_secret` | Link service authentication secret |
| `gateway_jwt_secret` | Gateway authentication secret |

Configuration loading and secret handling are implemented using the shared `dockloud/config` library.

## Dependencies

The service depends on the following Dockloud repositories:

- [`contract`](https://github.com/dockloud/contract) — gRPC and Protocol Buffers API definitions.
- [`service-auth`](https://github.com/dockloud/service-auth) — inter-service authentication.
- [`user-auth`](https://github.com/dockloud/user-auth) — user identity handling.
- [`config`](https://github.com/dockloud/config) — configuration and secret management.
- [`document`](https://github.com/dockloud/document) — document operations.
