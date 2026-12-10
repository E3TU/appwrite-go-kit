# appwrite-go-kit

A small Go library that connects a **self-hosted Appwrite** instance to a Go
web service, without hiding Appwrite behind its own API.

## What it is

- A **setup layer**, not a client. You give it one `Config`; it builds the
  Appwrite Go SDK client once and returns the SDK services you asked for.
- **Optional capabilities.** Auth, database, storage and functions are switched
  on individually. Anything you leave out is never built, and its accessor
  returns `(nil, false)`.
- **Four small additions** on top of the SDK: session middleware for Gin, a
  `User` value read from the request, public file URLs, and a `verify` command
  that checks a deployment.
- **Self-hosted only.** One endpoint, no cloud assumptions.

## What it is not

- Not a wrapper around the Appwrite SDK. Rows, files and function executions
  use the SDK's own methods and `query` helpers, so the Appwrite docs apply
  unchanged.
- Not a framework. No router, no models, no migrations, no ORM.
- Not a config loader. It never reads environment variables; your `main`
  parses them and passes a `Config`.

## Example

Before: every service repeats client setup, endpoint wiring, session parsing
and error handling.

```go
clt := client.New()                 // plus endpoint, project, key, timeout
svc := tablesdb.New(clt)
rows, err := svc.ListRows(dbID, "todos", svc.WithListRowsQueries(q))
```

After: one config, one client, only the capabilities you enabled.

```go
b, err := base.New(base.Config{
	ProjectID: "your-project",
	APIKey:    "your-api-key",
	Endpoint:  "https://appwrite.example.com/v1",
	Auth:      &base.AuthConfig{},
	DB:        &base.DBConfig{DatabaseID: "main"},
})

db, ok := b.DB()                   // (nil, false) when not configured
rows, err := db.TablesDB().ListRows(db.DatabaseID(), "todos", ...)
```

Requires Go 1.26.11. Targets Appwrite 2.7.x. The `sdk-for-go/v7` dependency is
pulled in automatically.

## Install

```sh
go get github.com/E3TU/appwrite-go-kit
```

## Setting up

```go
cfg := base.Config{
	ProjectID: "your-project",
	APIKey:    "your-api-key",
	Endpoint:  "https://appwrite.example.com/v1",

	Auth:      &base.AuthConfig{},
	DB:        &base.DBConfig{DatabaseID: "main"},
	Storage:   &base.StorageConfig{DefaultBucketID: "files"},
	Functions: &base.FunctionsConfig{},
}

b, err := base.New(cfg)
if err != nil {
	return err
}

db, ok := b.DB()
if !ok {
	return errors.New("database capability is disabled")
}

rows, err := db.TablesDB().ListRows(
	db.DatabaseID(),
	"todos",
	db.TablesDB().WithListRowsQueries([]string{query.Limit(25)}),
)
```

A nil capability block means disabled, and its accessor returns `(nil, false)`.
A `Config` with every block nil is valid: you get a configured client and no
services.

## Capabilities

| Block | Accessor | What you get |
|-------|----------|--------------|
| `AuthConfig` | `b.Auth()` | `*auth.Service`: session middleware, `UserFrom`, `Verify`, the SDK users service |
| `DBConfig` | `b.DB()` | `*database.Service`: bound database id plus `*tablesdb.TablesDB` |
| `StorageConfig` | `b.Storage()` | `*storage.Service`: `*storage.Storage` plus public file URLs |
| `FunctionsConfig` | `b.Functions()` | `*functions.Service`: `*functions.Functions` |

## Auth

`auth.Service.Middleware` reads the session cookie (`a_session_<project>` by
default) or a header you nominate, verifies it against Appwrite, and fails
closed with 401.

```go
if svc, ok := b.Auth(); ok {
	api := r.Group("/api")
	api.Use(svc.Middleware(""))   // "" = cookie only
	api.GET("/me", whoAmI)        // user is available via auth.UserFrom(c)
}
```

The session secret is also available directly with `svc.Verify(secret)`.

## File URLs

`PublicFileURL` and `PublicPreviewURL` build browser-facing links from
`Endpoint`. There is no separate public endpoint: a self-hosted deployment
exposes one address.

## Notes

- **Self-hosted only.** No cloud defaults.
- **No env reads.** The library never looks at environment variables; parse
  them in your own `main` and pass a `Config`. `appwrite-go-kit-template` shows
  one way to do it.
- **No network I/O in constructors.** `base.New` only validates and wires.
- **Internal packages.** `internal/` is not importable from outside the module.

## Checking a deployment

The module ships one binary that verifies connectivity and your ids:

```sh
APPWRITE_PROJECT_ID=... APPWRITE_API_KEY=... \
APPWRITE_ENDPOINT=https://appwrite.example.com/v1 \
go run github.com/E3TU/appwrite-go-kit/cmd/verify
```

It reports the server version, whether the project and API key work, and the
configured database and bucket ids. It exits non-zero on any failure.

## Also here

- [`DESIGN.md`](DESIGN.md) - the decisions behind the shape, one line each.
- [`examples/gin`](examples/gin) - a 40-line runnable example.
- Separate repo: `github.com/E3TU/appwrite-go-kit-template` - a full Gin service
  with todos, uploads, login and a SvelteKit frontend.
