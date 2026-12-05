# Addis Eats API — Day 57

## Project Overview

Addis Eats is a food delivery REST API developed using Go.

This project demonstrates REST API design, versioning, resource naming,
filtering, sorting, caching, and pagination.

## API Version

The current API version is v1.

All API routes use the `/v1` prefix.

## API Endpoints

| Method | Endpoint          | Description               | Success |
|--------|-------------------|---------------------------|---------|
| GET    | `/v1/health`      | Check API status          | 200     |
| GET    | `/v1/dishes`      | Retrieve paginated dishes | 200     |
| GET    | `/v1/dishes/{id}` | Retrieve one dish         | 200     |
| POST   | `/v1/orders`      | Create an order           | 201     |
| GET    | `/v1/orders/{id}` | Retrieve one order        | 200     |

## Dish Query Parameters

The `GET /v1/dishes` endpoint supports:

| Parameter | Description               | Default     |
|-----------|---------------------------|-------------|
| `page`    | Requested page number     | 1           |
| `limit`   | Number of dishes per page | 20          |
| `fasting` | Filter fasting dishes     | Not applied |
| `sort`    | Sort by name or price     | name        |

### Pagination Rules

- Default page: 1
- Default limit: 20
- Maximum limit: 100
- Page must be a positive integer.
- Limit must be a positive integer.
- A limit above 100 is capped at 100.
- An invalid page or limit returns HTTP 400.

### Sorting Options

| Value    | Meaning             |
|----------|---------------------|
| `name`   | Sort by dish name   |
| `price`  | Lowest price first  |
| `-price` | Highest price first |

### Pagination Example

Request:

`GET /v1/dishes?page=2&limit=3`

Example metadata:

```json
{
  "page": 2,
  "limit": 3,
  "total": 8,
  "pages": 3,
  "sort": "name",
  "filters": {}
}