# Go URL Shortener

A simple URL shortener service written in Go.
It provides a REST API to create, list, delete, and track short URLs using an in-memory storage backend.

## Features

- Create short URLs
- Redirect short URLs to original URLs
- List all stored URLs
- Delete URLs
- Track visit counts
- In-memory storage
- Graceful shutdown

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── http/
│   │   ├── errors.go
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   ├── response.go
│   │   └── router.go
│   └── url/
│       ├── errors.go
│       ├── memory_repository.go
│       ├── model.go
│       ├── repository.go
│       └── service.go
├── go.mod
└── go.sum
```

## Requirements

- Go 1.25.5 or newer

## Running the Server

```bash
go run ./cmd/server
```

Default port is `8080`.

Set a custom port:

```bash
PORT=9000 go run ./cmd/server
```

## API Endpoints

POST `/api/urls`  
Create a short URL

GET `/{code}`  
Redirect to original URL

GET `/api/urls`  
List all URLs

DELETE `/api/urls/{code}`  
Delete a URL

GET `/api/urls/{code}/stats`  
Get visit statistics

## Notes

- Data is stored in memory and cleared on restart
- Only HTTP and HTTPS URLs are supported
- Intended for learning and experimentation

## License

MIT
