

# Addis Eats API — Day 56: Routing and Controllers

A Go REST API for the Addis Eats application. This project focuses on organizing API routes, handling path parameters and query strings, separating controllers by resource, and returning consistent JSON responses.

## Requirements

- Go 1.22 or later
- Git

## Run the API

From this project directory:

```bash
go mod tidy
go run ./cmd/api
```

The API runs on the address configured in the application.

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Check API health |
| GET | `/menu` | Retrieve the menu |
| GET | `/menu/{id}` | Retrieve one dish |
| POST | `/orders` | Create an order |
| GET | `/orders/{id}` | Retrieve one order |

## Menu Filtering and Sorting

The menu endpoint supports query parameters.

| Parameter | Example | Description |
|---|---|---|
| `fasting` | `?fasting=true` | Show fasting dishes |
| `fasting` | `?fasting=false` | Show non-fasting dishes |
| `sort` | `?sort=name` | Sort by dish name |
| `sort` | `?sort=price` | Sort by price, ascending |
| `sort` | `?sort=-price` | Sort by price, descending |

Examples:

```http
GET /menu
GET /menu?fasting=true
GET /menu?sort=price
GET /menu?fasting=false&sort=-price
GET /menu?sort=colour
```

Only supported sort values are accepted. An unsupported sort value should return a `400 Bad Request`.

## JSON Response Contract

### Successful resource response — 200

```json
{
  "data": {
    "id": "dish-id",
    "name": "Doro Wat",
    "price_santim": 65000,
    "is_fasting": false
  }
}
```

### Successful collection response — 200

```json
{
  "data": [],
  "meta": {
    "count": 0,
    "sort": "name",
    "filters": {}
  }
}
```

### Created resource — 201

A successful order creation returns the created resource and a `Location` header pointing to the new order.

### Error response

```json
{
  "error": {
    "message": "the requested resource was not found"
  }
}
```

## Project Structure

```text
.
├── cmd/
│   └── api/
│       ├── main.go
│       ├── routes.go
│       ├── helpers.go
│       ├── errors.go
│       ├── menu.go
│       └── orders.go
├── internal/
│   ├── menu/
│   └── order/
├── go.mod
└── README.md
```

- `routes.go` registers API routes.
- `helpers.go` contains shared request and response helpers.
- `menu.go` contains menu controllers.
- `orders.go` contains order controllers.
- `internal/menu/` contains menu models and storage logic.
- `internal/order/` contains order models and storage logic.

## Design Decisions

- `/menu` and `/menu/` are treated as different paths.
- Routes are organized around resources such as menu and orders.
- HTTP methods describe the action; verbs are not added to resource paths.
- API versioning can be introduced through a prefix such as `/api/v1`.
- Ethiopian calendar presentation and conversion belong in the frontend; the API stores and returns standard timestamps.

## Known Limitations

- Order ownership is not yet enforced. An order ID may allow another user to retrieve order information. This must be addressed when authentication and authorization are implemented.
- The API currently uses the storage implementation configured for this learning project; persistent database storage is a later development step.
- Method-not-allowed responses still use the default `ServeMux` behavior and will be improved in a later lesson.

## Validation

Run these commands from the project directory:

```bash
gofmt -l .
go test ./...
go vet ./...
go build ./...
