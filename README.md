# Fiber User Management API

A robust RESTful API built in Go using GoFiber, SQLC, and PostgreSQL to manage users and calculate their age dynamically from their date of birth.

## 🗂️ Project Structure

```
├── cmd
│   └── server
│       └── main.go         # Application entrypoint
├── config
│   └── config.go       # Configuration loader
├── db
│   ├── conn.go         # PostgreSQL connection pool setup
│   ├── migrations      # SQL schema migrations (up/down)
│   ├── queries         # SQLC raw queries
│   └── sqlc            # Generated Go DB access code by SQLC
├── internal
│   ├── handler         # HTTP transport layer and routing handlers
│   ├── logger          # Uber Zap structured logger setup
│   ├── middleware      # Custom middleware (RequestId injection and request logging)
│   ├── models          # Domain models and standardized sentinel errors
│   ├── repository      # Data access layer interfacing with SQLC
│   ├── routes          # API routes registrations
│   └── service         # Business logic layer (age calculations and validation)
├── Dockerfile          # Multi-stage Docker production build
├── docker-compose.yml  # Docker multi-service local environment (Postgres + API)
├── sqlc.yaml           # SQLC tool configuration
└── go.mod              # Project dependencies
```

---

## 🔧 Tech Stack

- **Go 1.26**
- **GoFiber (v3)** - High-performance web framework.
- **SQLC** - Type-safe SQL builder/compiler generating database access layers from raw SQL queries.
- **PostgreSQL** - Relational database.
- **Uber Zap** - Fast, structured, leveled logging.
- **go-playground/validator (v10)** - Struct and input field validation.
- **Docker & Docker Compose** - For simplified containerized deployment.

---

## 🚀 Getting Started

### Prerequisites

- [Go](https://go.dev/doc/install) (v1.26+)
- [Docker & Docker Compose](https://docs.docker.com/engine/install/) (Optional, if running via container)
- [PostgreSQL](https://www.postgresql.org/download/) (Optional, if running locally without Docker)
- [SQLC](https://sqlc.dev/) (Optional, only if you modify SQL queries)

---

### Run using Docker Compose (Recommended)

1. Make sure you have Docker running.
2. Spin up the entire environment (database and application container):
   ```bash
   docker-compose up --build
   ```
3. The server will start on port `3000`. The migrations are automatically applied on startup via the postgres docker initialization directory.

---

### Run Locally

1. **Configure Environment Variables**:
   Copy `sample.env` to `.env` and adjust database credentials as necessary:
   ```bash
   cp sample.env .env
   ```
   *Example `.env`:*
   ```env
   PORT=3000
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASS=postgres
   DB_NAME=appdb
   DB_SSL_MODE=disable
   DATABASE_URL=postgres://postgres:postgres@localhost:5432/appdb?sslmode=disable
   ```

2. **Run Migrations**:
   Ensure a PostgreSQL database is running locally. Create the database specified in `.env` (e.g., `appdb`), and apply the migration file located at `./db/migrations/0001_create_users.up.sql`.

3. **Start the Application**:
   ```bash
   go run cmd/server/main.go
   ```

---

## 🧪 Running Tests

To run the unit tests (including the age calculation business logic and request validation rules):
```bash
go test ./...
```

---

## 🔄 API Endpoints

### 1. Create User
- **Route**: `POST /users`
- **Request Body**:
  ```json
  {
    "name": "Jane Doe",
    "dob": "1995-10-15"
  }
  ```
- **Response** (Status `201 Created`):
  ```json
  {
    "id": 1,
    "name": "Jane Doe",
    "dob": "1995-10-15"
  }
  ```
- **Validation Rules**:
  - `name`: Required, non-empty.
  - `dob`: Required, must format as `YYYY-MM-DD`, and cannot be in the future.

---

### 2. Get User by ID
- **Route**: `GET /users/:id`
- **Response** (Status `200 OK`):
  ```json
  {
    "id": 1,
    "name": "Jane Doe",
    "dob": "1995-10-15",
    "age": 30
  }
  ```
  *(Note: The age is dynamically calculated using Go's time package when fetched.)*

---

### 3. Update User
- **Route**: `PUT /users/:id`
- **Request Body**:
  ```json
  {
    "name": "Jane Doe Updated",
    "dob": "1995-10-20"
  }
  ```
- **Response** (Status `200 OK`):
  ```json
  {
    "id": 1,
    "name": "Jane Doe Updated",
    "dob": "1995-10-20"
  }
  ```

---

### 4. Delete User
- **Route**: `DELETE /users/:id`
- **Response** (Status `204 No Content`):
  - No response body is returned.

---

### 5. List All Users
- **Route**: `GET /users`
- **Query Parameters (Optional for Pagination)**:
  - `page` (default: `1`): The page number.
  - `size` (default: `10`): Number of users per page (max: `100`).
- **Response** (Status `200 OK`):
  ```json
  [
    {
      "id": 1,
      "name": "Jane Doe Updated",
      "dob": "1995-10-20",
      "age": 30
    }
  ]
  ```
- **Pagination Headers**:
  The response returns pagination metadata via custom HTTP headers:
  - `X-Page`: Current page index
  - `X-Size`: Page size
  - `X-Total-Count`: Total number of users matching the query
  - `X-Total-Pages`: Total number of pages available

---

### 6. Health Check
- **Route**: `GET /health`
- **Response** (Status `200 OK`):
  ```json
  {
    "status": "ok"
  }
  ```

---

## 🛡️ Middlewares

1. **Request ID Injection**:
   Every response includes an `X-Request-ID` header containing a UUID which is also attached to the context logger.
2. **Request Logging**:
   The application intercepts every HTTP request and prints a structured JSON log message via Uber Zap detailing:
   - Request `method` and `path`
   - Response status code (`status`)
   - The unique `request_id`
   - Request processing duration (`duration_ms`)
