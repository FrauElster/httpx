# httpx

Minimal helpers for working with HTTP in Go: parse JSON request/response bodies safely and write consistent JSON responses and errors.

- Strict JSON parsing with required-field validation based on struct `json` tags
- Safe body re-use: transparently restores `r.Body` / `resp.Body` after reading
- Consistent JSON responses with optional pretty-print in development
- Error handling integrated with `errorx` and `logger` (codes, messages, status)

If you plan to publish it, use a proper module path (e.g. `github.com/frauelster/httpx`) and `go get` it in consumers.

## Quick start

### Parse request JSON into a struct
```/dev/null/main.go#L1-60
package main

import (
    "net/http"

    "github.com/frauelster/httpx"
)

type CreateUserReq struct {
    Email string `json:"email"`            // required
    Name  string `json:"name,omitempty"`   // optional
}

func handler(w http.ResponseWriter, r *http.Request) {
    // Parse JSON body with strict validation:
    // - Fails if body is empty
    // - Fails if required fields (non-omitempty) are missing
    // - Restores r.Body so middlewares can read it again
    req, err := httpx.ParseReqBody[CreateUserReq](r)
    if err != nil {
        httpx.WriteError(w, err)
        return
    }

    // Do something with req...
    httpx.WriteJSON(w, http.StatusCreated, map[string]any{
        "status": "ok",
        "email":  req.Email,
    })
}

func main() {
    // For pretty-printed JSON responses in dev:
    httpx.EnableDevMode()

    http.HandleFunc("/users", handler)
    http.ListenAndServe(":8080", nil)
}
```

### Parse response JSON from an HTTP client
```/dev/null/client.go#L1-60
package main

import (
    "net/http"

    "github.com/frauelster/httpx"
)

type User struct {
    Email string `json:"email"`
    Name  string `json:"name,omitempty"`
}

func fetchUser() (User, error) {
    resp, err := http.Get("http://localhost:8080/users/123")
    if err != nil {
        return User{}, err
    }
    defer resp.Body.Close()

    // ParseRespBody restores resp.Body after reading
    return httpx.ParseRespBody[User](resp)
}
```

### Parse raw JSON bytes
```/dev/null/parse_bytes.go#L1-40
package main

import "github.com/frauelster/httpx"

type Payload struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

func parse(data []byte) (Payload, error) {
    // Validates required fields using json tags
    return httpx.ParseData[Payload](data)
}
```

## API

- `func ParseReqBody[T any](r *http.Request) (T, error)`
  - Reads `r.Body`, decodes JSON into `T`, validates required fields, and restores `r.Body`.

- `func ParseRespBody[T any](resp *http.Response) (T, error)`
  - Reads `resp.Body`, decodes JSON into `T`, validates required fields, and restores `resp.Body`.

- `func ParseData[T any](data []byte) (T, error)`
  - Decodes JSON into `T` and validates required fields.

- `func WriteJSON(w http.ResponseWriter, status int, v any)`
  - Writes JSON with `Content-Type: application/json`. Pretty-prints when dev mode is enabled.

- `func WriteError(w http.ResponseWriter, err error)`
  - Writes an error response. If the error is an `*errorx.AppError`, its fields are used.
  - When dev mode is enabled, includes extra diagnostics (cause, origin).
  - Logs internal errors (5xx) using `logger`.

- `func EnableDevMode()`
  - Enables pretty-printed JSON and developer-oriented error bodies.

## Required-field validation

Fields are considered required unless:
- They are unexported or `json:"-"`
- Their tag includes `omitempty`

For example:
```/dev/null/example.go#L1-30
type Example struct {
    A string `json:"a"`             // required
    B string `json:"b,omitempty"`   // optional
    C int    `json:"c"`             // required
}
```
If the incoming JSON omits `a` or `c`, parsing fails with a descriptive error.

Arrays and slices are validated element-wise.

## Error handling

This library integrates with `errorx` and `logger`:
- Non-`AppError` values are wrapped into a generic internal error
- Missing status codes default to `500`, with a log entry
- `WriteError` returns either the `AppError` or a developer-augmented view depending on dev mode

You’ll want to define your own errors using `errorx` in your application and return them through your handlers.

## Notes

- Bodies are restored after reads, enabling middlewares to re-read them.
- Empty bodies are rejected to avoid ambiguous behavior.
- `EnableDevMode` is global; use it only in development.
- Keep your struct tags consistent—this library trusts `json` tags to decide required vs optional fields.
