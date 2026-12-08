# Addis Eats Backend

REST API for the Addis Eats food delivery application, built with Go.

## Features

- List dishes with pagination, filtering, and sorting
- Retrieve individual dishes
- Create food delivery orders
- Retrieve orders and update their status
- Request validation and structured error responses
- Structured logging with Go's `slog`
- Request ID correlation across logs
- Sensitive phone-number redaction
- Swagger API documentation

## Technology Stack

- Go 1.22.2
- `net/http`
- `log/slog`
- Swaggo / Swagger UI
- JSON file-based menu storage
- In-memory order storage

## Project Structure

```text
Day-60-logging-docs/
├── cmd/
│   └── api/
│       ├── main.go
│       ├── routes.go
│       ├── middleware.go
│       ├── handlers.go
│       ├── menu.go
│       ├── orders.go
│       ├── helpers.go
│       ├── errors.go
│       └── doc_types.go
├── data/
│   └── dishes.json
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── delivery/
│   ├── menu/
│   ├── order/
│   └── validator/
├── requests.http
├── go.mod
└── go.sum
```

## Requirements

- Go 1.22.2 or later
- Git

## Installation and Running

Clone the repository and enter the project directory.

Install dependencies:

```bash
go mod tidy
```

Run in development mode:

```bash
APP_ENV=development go run ./cmd/api
```

The API runs at:

```text
http://localhost:8080
```

Production-style logging:

```bash
APP_ENV=production go run ./cmd/api
```

### Environment Variables

| Variable     | Default                | Description                       |
|--------------|------------------------|-----------------------------------|
| APP_ENV      | Other than development | Controls logging format and level |
| API_ADDR     | :8080                  | API listening address             |
| CORS_ORIGINS | http://localhost:3000  | Allowed frontend origins          |

## API Endpoints

| Method  | Endpoint          | Description         |
|---------|-------------------|---------------------|
| GET     | `/v1/health`      | Health check        |
| GET     | `/v1/dishes`      | List dishes         |
| GET     | `/v1/dishes/{id}` | Retrieve a dish     |
| POST    | `/v1/orders`      | Create an order     |
| GET     | `/v1/orders/{id}` | Retrieve an order   |
| PATCH   | `/v1/orders/{id}` | Update order status |

### List Dishes

```text
GET /v1/dishes?page=1&limit=20&fasting=true&sort=price
```

Query parameters:

- `page`: Page number, default 1.
- `limit`: Items per page, default 20, maximum 100.
- `fasting`: Optional fasting-food filter.
- `sort`: `name`, `price`, or `-price`; default `name`.

Dish listing supports ETag-based conditional requests.

### Create an Order

```http
POST /v1/orders
Content-Type: application/json
```

Example:

```json
{
  "area": "Bole",
  "phone": "0911223344",
  "dish_ids": ["d1", "d2"]
}
```

The API validates delivery areas, phone numbers, dish IDs, and duplicate items.

### Update Order Status

```http
PATCH /v1/orders/{id}
Content-Type: application/json
```

Example:

```json
{
  "status": "accepted"
}
```

Supported statuses:

- `placed`
- `accepted`
- `cooking`
- `on_the_way`
- `delivered`

Valid transitions are enforced by the order logic.

## Swagger Documentation

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

Regenerate the documentation after changing API annotations:

```bash
swag init -g main.go -d ./cmd/api,./internal/menu,./internal/order,./internal/delivery -o ./docs --parseInternal
```

Generated files:

- `docs/docs.go`
- `docs/swagger.json`
- `docs/swagger.yaml`

Commit the generated `docs/` directory with the source code.

## Structured Logging

The API uses Go's `log/slog`.

- Development: readable text logs at Debug level.
- Other environments: JSON logs at Info level.
- Request IDs correlate request and error logs.
- Request completion logs include HTTP status, duration in milliseconds, and response bytes.
- Sensitive phone information is redacted through custom logging methods.
- Health-check requests are excluded from routine request-completion logs.

Logs are written to standard output. The application does not manage log files.

Sensitive information such as authorization headers, passwords, raw request bodies, and complete phone numbers must not be logged.

## Testing and Validation

Run tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

Format Go code:

```bash
gofmt -w cmd/api internal
```

Check formatting:

```bash
gofmt -l cmd/api internal
```

## HTTP Request Examples

Use the included `requests.http` file with the VS Code REST Client extension to test API endpoints.

## License

Educational project developed as part of the IBT College Canada CodeOps Full Stack Software Development program.
