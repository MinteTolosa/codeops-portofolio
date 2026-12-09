
## Authorisation and Permission Matrix

The API uses role-based access control (RBAC) and ownership
checks. Users can only access resources they are authorised
to use.

| Endpoint              | Customer              | Courier                | Restaurant      |
|-----------------------|-----------------------|------------------------|-----------------|
| GET /v1/dishes        | Public                | Public                 | Public          |
| POST /v1/dishes       | No                    | No                     | Own menu only   |
| PATCH /v1/dishes/{id} | No                    | No                     | Own dish only   |
| POST /v1/orders       | Yes                   | No                     | No              |
| GET /v1/orders        | Own orders only       | Assigned only          | Own menu orders |
| GET /v1/orders/{id}   | Own only              | Assigned only          | Own menu only   |
| PATCH /v1/orders/{id} |Cancel own if pending  |Update assigned status  |Accept/reject own|

### HTTP Authorisation Responses

- 401: Missing or invalid authentication.
- 403: Authenticated user does not have permission for the route.
- 404: Requested object does not exist or belongs to someone else.

### Object-Level Security Decision

For private objects such as orders, Addis Eats returns 404
when a user attempts to access another user's resource.
This prevents the API from revealing whether that resource exists.
