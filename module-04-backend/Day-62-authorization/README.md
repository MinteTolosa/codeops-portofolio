## Authorization and Permission Matrix

The Addis Eats API uses role-based access control (RBAC) and object-level authorization. Authentication identifies the user, route authorization checks the user's role, and ownership checks determine whether the user can access or modify a specific resource.

| Endpoint | Customer | Courier | Restaurant |
|---|---|---|---|
| GET /v1/dishes | Public | Public | Public |
| GET /v1/dishes/{id} | Public | Public | Public |
| POST /v1/dishes | No | No | Own menu only |
| PATCH /v1/dishes/{id} | No | No | Own dish only |
| POST /v1/orders | Yes | No | No |
| GET /v1/orders | Own orders only | Assigned orders only | Own restaurant orders |
| GET /v1/orders/{id} | Own orders only | Assigned orders only | Own restaurant orders |
| PATCH /v1/orders/{id} | Cancel own pending order | Update assigned order status | Update own restaurant orders according to permitted transitions |

### HTTP Authorization Responses

- **401 Unauthorized:** Authentication is missing or invalid.
- **403 Forbidden:** The authenticated user does not have permission to access the route.
- **404 Not Found:** The requested object does not exist or belongs to another user.

### Object-Level Security and BOLA Prevention

The API checks resource ownership after loading an object. Customers can access their own orders, couriers can access orders assigned to them, and restaurants can access orders associated with their restaurant.

For private objects, an unauthorized request returns the same 404 response as a request for a nonexistent object. This prevents the API from revealing whether another user's resource exists.

### Collection-Level Authorization

Order lists are filtered using the authenticated user's ID and role. User-supplied query parameters cannot override these authorization filters.

### Dish Ownership

Restaurant ownership is assigned by the server using the authenticated user's identity. The API does not trust a restaurant ID supplied in the request body.