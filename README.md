# Books API

A simple in-memory REST API for managing a book collection, built with Go's standard library `net/http` — no external frameworks or dependencies.

## Features

- Full CRUD operations for books (Create, Read, Update, Delete)
- In-memory storage using a Go map (data resets on server restart)
- Auto-incrementing, thread-safe book IDs (via `sync/atomic`)
- Zero external dependencies — uses only Go's standard library
- Method-based routing (Go 1.22+ `net/http` pattern matching)

## Requirements

- Go 1.22 or later (required for method-based routing patterns like `"GET /books/{id}"`)

## Running locally

```bash
go run main.go
```

The server starts on port `3000`.

## Book Model

```json
{
  "id": 1,
  "name": "The Go Programming Language",
  "author": "Alan Donovan",
  "genre": "Programming",
  "rating": 4.8
}
```

## Endpoints

| Method | Endpoint        | Description                  |
|--------|-----------------|-------------------------------|
| GET    | `/books`        | Get all books                 |
| GET    | `/books/{id}`   | Get a single book by ID       |
| POST   | `/books`        | Add a new book                |
| PUT    | `/books`        | Update an existing book       |
| DELETE | `/books/{id}`   | Delete a book by ID           |

---

### Get all books

```bash
curl http://localhost:3000/books
```

### Get a single book

```bash
curl http://localhost:3000/books/1
```

### Add a book

```bash
curl -X POST http://localhost:3000/books \
  -H "Content-Type: application/json" \
  -d '{"name":"The Go Programming Language","author":"Alan Donovan","genre":"Programming","rating":4.8}'
```

**Response:**
```json
{
  "success": true,
  "message": "Book added successfully"
}
```

> Note: the `id` field is assigned automatically by the server — you don't need to include it when creating a book.

### Update a book

```bash
curl -X PUT http://localhost:3000/books \
  -H "Content-Type: application/json" \
  -d '{"id":1,"name":"The Go Programming Language","author":"Alan Donovan","genre":"Programming","rating":5.0}'
```

> Note: this is a full replace — all fields must be included, or missing fields will be overwritten with empty/zero values. Requires a valid `id` matching an existing book.

### Delete a book

```bash
curl -X DELETE http://localhost:3000/books/1
```

Returns `204 No Content` on success.

## Build

```bash
go build -o books-api
./books-api
```

## Known Limitations

- Data is stored in memory only — all books are lost when the server restarts
- `UpdateBook` does not check whether the book ID exists before writing, so it may implicitly create a new book if a nonexistent ID is provided
- No authentication or rate limiting — not intended for production use as-is

## License

MIT