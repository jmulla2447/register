# MyApp

A full-stack app with a **Go (Gin + GORM + SQLite)** backend and a **React (Vite)** frontend.

> Replace `myapp` with your real module/project name. Remove any package from the tables below that you did not actually install.

---

## Table of contents

1. [Architecture](#architecture)
2. [Project structure](#project-structure)
3. [Backend: layers explained](#backend-layers-explained)
4. [Backend: packages and why we use them](#backend-packages-and-why-we-use-them)
5. [Frontend: React and packages](#frontend-react-and-packages)
6. [Environment variables](#environment-variables)
7. [Running the project](#running-the-project)
8. [Database and migrations](#database-and-migrations)
9. [API endpoints](#api-endpoints)
10. [Problems we faced and how we fixed them](#problems-we-faced-and-how-we-fixed-them)
11. [Production checklist](#production-checklist)

---

## Architecture

```
React  →  Router  →  Middleware  →  Handler  →  Service  →  Repository  →  DB
(UI)     (URLs)      (CORS, log)    (HTTP)      (rules)      (SQL/GORM)    (SQLite)
```

Each layer has **one job**. This is what keeps the code from becoming "litter in two files".

---

## Project structure

```
myapp/
├── cmd/api/main.go              # entry point: loads config, connects DB, wires layers
├── internal/
│   ├── config/config.go         # reads environment variables once
│   ├── models/user.go           # plain structs (DB tables)
│   ├── repository/user_repository.go   # database access only
│   ├── service/user_service.go         # business rules only
│   ├── handler/user_handler.go         # HTTP only (gin.Context lives here)
│   └── router/router.go                # routes + CORS
├── migrations/
│   ├── migrations.go            # embeds and runs the SQL files
│   ├── 001_create_users.up.sql
│   └── 001_create_users.down.sql
├── frontend/                    # React app (Vite)
│   ├── src/
│   │   ├── api/                 # all calls to the Go API live here
│   │   ├── components/
│   │   └── pages/
│   ├── package.json
│   └── .env.example
├── .env.example
├── .gitignore
└── go.mod
```

---

## Backend: layers explained

| Layer | Folder | Responsibility | Must NOT do |
|---|---|---|---|
| **Model** | `models/` | Structs that describe the data (and DB table) | Any logic |
| **Repository** | `repository/` | All database access (GORM queries) | Business rules, HTTP |
| **Service** | `service/` | Business rules: validation, password hashing, "username must be unique" | Know about HTTP or `gin.Context` |
| **Handler** (controller) | `handler/` | Reads the request, validates input shape, calls the service, writes JSON | SQL, business rules |
| **Router** | `router/` | Maps URL + method to a handler, attaches middleware (CORS) | Any logic |
| **Config** | `config/` | Reads env vars in one place | Anything else |
| **main.go** | `cmd/api/` | Creates every object and connects them (dependency injection) | Business logic |

### Rules we follow

1. **`*gin.Context` is only allowed in the router, middleware and handler.** The service and repository receive plain values plus a standard `context.Context`.
2. The handler passes `c.Request.Context()` (not `c`) down to the service.
3. Dependencies are passed through constructors (`NewUserService(repo)`), never global variables.
4. The repository is an **interface**, so the service can be tested with a fake.

### Example flow: register a user

1. React sends `POST /api/users` with `{ "username": "...", "password": "..." }`.
2. **Handler** parses and validates the JSON.
3. **Service** checks the fields, hashes the password with bcrypt.
4. **Repository** saves the row with GORM (`Create(u).Error`).
5. Handler returns `201 Created` with the user (password is never returned).

---

## Backend: packages and why we use them

| Package | Why we use it |
|---|---|
| `github.com/gin-gonic/gin` | Web framework: routing, JSON binding (`ShouldBindJSON`), middleware. Less boilerplate than raw `net/http`. |
| `github.com/gin-contrib/cors` | Adds the CORS headers so the React app (different port/domain) is allowed to call the API. |
| `gorm.io/gorm` | ORM: lets us read/write the database with Go structs instead of hand-written SQL. |
| `gorm.io/driver/sqlite` | GORM driver for SQLite. Good for development and small apps. Swap for `gorm.io/driver/postgres` in production. |
| `github.com/joho/godotenv` | Loads the `.env` file into environment variables (Go does not do this by itself). |
| `golang.org/x/crypto/bcrypt` | Hashes passwords so we never store them in plain text. |
| `embed` (standard library) | Packs the `.sql` migration files into the compiled program. |
| `context` (standard library) | Carries timeouts and cancellation from the HTTP request down to the database. |

Install everything:

```bash
go mod tidy
```

---

## Frontend: React and packages

The frontend lives in `frontend/` and talks to the Go API over HTTP (JSON).

| Package | Why we use it |
|---|---|
| `react`, `react-dom` | The UI library. Components describe the screen; React updates it when data changes. |
| `vite` | Dev server and build tool. Very fast start-up and hot reload. Its dev server runs on port `5173`. |
| `@vitejs/plugin-react` | Lets Vite understand JSX and enables React fast refresh. |
| `react-router-dom` *(if used)* | Client-side page navigation (`/login`, `/register`, `/dashboard`) without full page reloads. |
| `axios` *(optional, if used)* | HTTP client. The built-in `fetch` works too; axios adds interceptors and simpler error handling. |
| `eslint` *(optional)* | Catches common mistakes while coding. |

### How React talks to Go

- All API calls live in **one folder** (`frontend/src/api/`), not scattered in components.
- The API address comes from an env variable, never hard-coded:

```js
// frontend/src/api/client.js
const API = import.meta.env.VITE_API_URL; // http://localhost:8080/api

export async function registerUser(username, password) {
  const res = await fetch(`${API}/users`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });
  if (!res.ok) throw new Error((await res.json()).error || "Request failed");
  return res.json();
}
```

- All Go routes start with `/api` so they never clash with React routes.
- In development the browser blocks cross-origin calls (5173 → 8080) unless Go sends CORS headers. That is why the CORS middleware exists.
- Variables in the frontend `.env` are **public** (visible in the built JavaScript). Never put secrets there.

---

## Environment variables

### Backend: `.env` (project root)

```
PORT=8080
FRONTEND_URL=http://localhost:5173
DB_PATH=./app.db
GIN_MODE=debug
```

### Frontend: `frontend/.env`

```
VITE_API_URL=http://localhost:8080/api
```

Copy the `.env.example` files and fill in your values. **Never commit the real `.env`.**

Production notes:
- `FRONTEND_URL` must exactly match the domain React is served from (`https://myapp.com`, no trailing slash).
- Set `GIN_MODE=release`.
- In production, set variables in your host / Docker / dashboard instead of shipping a `.env` file.

---

## Running the project

### Backend

```bash
# run from the project root (where .env and go.mod are)
go mod tidy
go run ./cmd/api
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`.

---

## Database and migrations

- Database: **SQLite** file `app.db` (development).
- Table creation: SQL files in `migrations/`, embedded and executed on startup by `migrations.Run(db)`.
- During early development, `db.AutoMigrate(&models.User{})` is an acceptable shortcut.

Check the database:

```bash
sqlite3 app.db ".tables"
sqlite3 app.db ".schema users"
```

---

## API endpoints

| Method | URL | Body | Description |
|---|---|---|---|
| `POST` | `/api/users` | `{ "username", "password" }` | Register a user |
| `GET` | `/api/users/:id` | none | Get a user by ID |

Errors return `{ "error": "message" }` with an appropriate status code.

---

## Problems we faced and how we fixed them

### 1. Code was scattered across two files

**Problem:** HTTP parsing, business rules and SQL were mixed together.
**Fix:** Split into Handler → Service → Repository, each with one job (see [Backend: layers explained](#backend-layers-explained)).

### 2. "Why can't I use `*gin.Context` in the service?"

**Problem:** Passing `gin.Context` into the service ties business logic to Gin and makes testing hard.
**Fix:** Only the handler uses `gin.Context`. It passes `c.Request.Context()` and plain values to the service.

### 3. Compile error in the repository: `r.db.Create(u)`

**Problem:** GORM's `Create` returns `*gorm.DB`, not `error`, so `return r.db.Create(u)` does not compile.
**Fix:**

```go
return r.db.WithContext(ctx).Create(u).Error
```

Also make sure the repo struct holds `*gorm.DB` (not `*sql.DB`) and the interface method name matches what the service calls.

### 4. `FRONTEND_URL` was empty and the router crashed

**Problem:** `os.Getenv("FRONTEND_URL")` printed nothing. Go does not read `.env` automatically, so the CORS config received an empty origin and panicked.
**Fix:** Call `godotenv.Load()` **before** reading variables, and run the app from the folder that contains `.env`. Add a fallback value for safety.

```go
_ = godotenv.Load()
url := os.Getenv("FRONTEND_URL")
if url == "" {
    url = "http://localhost:5173"
}
```

Also check the file is named exactly `.env` (not `.env.txt`).

### 5. `[GIN-debug] [WARNING] Running in "debug" mode`

**Problem:** Looked like an error, but it is only a notice.
**Fix:** Ignore in development. In production set `GIN_MODE=release`.

### 6. `SQL logic error: no such table: users`

**Problem:** The table was never created in the database file the app opened.
**Fix:** Run `AutoMigrate` or the SQL migration at startup, **before** the server starts. Make sure the app and `sqlite3` use the same `app.db` (the path is relative to the folder you run the command from).

### 7. `//go:embed` returned an empty string / migration did nothing

**Problems and fixes:**
- The SQL file was empty or unsaved. Check with `wc -c migrations/001_create_users.up.sql`.
- `//go:embed` cannot use `..` paths, so `cmd/api/main.go` cannot embed `migrations/` from the project root.
- **Fix:** Put a small `migrations.go` file **inside** `migrations/` that embeds `*.up.sql`, and call `migrations.Run(db)` from `main.go`. It returns a clear error if a file is empty.

### 8. Passwords stored in plain text

**Problem:** The service saved the raw password.
**Fix:** Hash in the service with `bcrypt.GenerateFromPassword`, and hide the field in JSON with `json:"-"`.

### 9. Internal errors leaked to the frontend

**Problem:** Returning `err.Error()` can expose SQL details.
**Fix:** Log the real error on the server and send a safe message. Use specific errors (e.g. duplicate username → `409 Conflict`).

### 10. Browser blocked requests from React to Go (CORS)

**Problem:** React on `:5173` calling Go on `:8080` is a cross-origin request.
**Fix:** CORS middleware with `AllowOrigins: []string{FRONTEND_URL}`. In production, either serve both under one domain (Nginx proxy `/api`) or set `FRONTEND_URL` to the exact domain.

---

## Production checklist

- [ ] Switch SQLite to Postgres (or MySQL) for multiple users and multiple instances
- [ ] Replace `AutoMigrate` / re-run SQL with versioned migrations (`golang-migrate` or `goose`)
- [ ] Hash passwords with bcrypt (done) and never log them
- [ ] Return safe error messages; log details server-side
- [ ] Use `http.Server` with timeouts and graceful shutdown instead of `r.Run()`
- [ ] Set `GIN_MODE=release`
- [ ] Serve over HTTPS
- [ ] Set `FRONTEND_URL` to the exact production domain (never `*`)
- [ ] Add rate limiting on login/register
- [ ] Add a `/health` endpoint
- [ ] Use structured logging (`log/slog`)
- [ ] Run `go vet` and `go test ./...` in CI
- [ ] Add `.env`, `app.db`, `node_modules/`, `dist/` to `.gitignore`

---

## License

Add your license here.
