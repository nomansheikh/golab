# golab

A small Go playground: a contact-form web server built on the standard
library, plus a file of Go language basics.

## Requirements

- Go 1.27+

## Run

```sh
go run .
```

The server listens on http://localhost:8080.

## Routes

| Method | Path            | Description                          |
| ------ | --------------- | ------------------------------------ |
| GET    | `/`             | Contact form page (`templates/home.html`) |
| POST   | `/api/messages` | Accepts a JSON message               |

### POST /api/messages

```sh
curl -X POST localhost:8080/api/messages \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ana","email":"ana@example.org","message":"Hello there, team"}'
```

Validation rules:

- `name` is required
- `email` must be a valid address
- `message` must be 10 to 100 characters
- unknown fields and bodies over 64 KiB are rejected

Returns `200` on success and `400` with a JSON `Message` on failure.

## Test

```sh
go test ./...
```

## Layout

- `main.go` – HTTP server, routes and validation
- `main_test.go` – handler tests
- `lab.go` – Go basics exercises (variables, maps, slices, structs,
  methods, errors, loops)
- `templates/` – HTML templates embedded with `go:embed`
