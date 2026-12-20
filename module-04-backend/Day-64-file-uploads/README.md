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
## Security Audit — Day 63

### 1. Threat Model
The API security review considered:
- Unauthorized access to protected endpoints.
- Brute-force login attempts.
- Resource exhaustion through excessive requests and large inputs.
- Hostile input, injection, and mass-assignment attacks.
- Exposure of secrets and sensitive information.
- Cross-origin requests and insecure transport.

### 2. Rate Limiting and Resource Exhaustion
- Global API rate limiter implemented.
- Login attempts limited per client IP.
- HTTP 429 responses include Retry-After headers.
- Inactive login limiter entries are cleaned up.
- Rate limiter map access is protected by a mutex.
- Request body limits, timeouts, and pagination limits help control resource usage.

Manual tests confirmed:
- Login attempts beyond the configured limit return HTTP 429.
- Global requests beyond the configured limit return HTTP 429.
- Retry-After headers were returned in the tested rate-limit responses.

### 3. Hostile Input
Security controls reviewed include:
- Strict JSON request decoding.
- Validation of incoming data.
- Server-controlled ownership and calculated values.
- Parameterized SQL queries for database operations.
- Safe handling of user-controlled output.
- JSON content types and security response headers.
- Avoiding verbose internal error details in API responses.

### 4. Transport and Configuration
- JWT signing secret is loaded from the JWT_SECRET environment variable.
- Application startup fails if JWT_SECRET is missing.
- Untrusted CORS origins are not granted Access-Control-Allow-Origin.
- Vary: Origin is included in the tested response.
- Security headers include X-Content-Type-Options and X-Frame-Options.
- Production HTTPS and HSTS configuration must be verified at deployment.

### 5. Automated Verification

Go toolchain:
- Go 1.27.5

Updated dependencies:
- golang.org/x/net v0.64.0
- golang.org/x/crypto v0.60.0
- golang.org/x/mod v0.40.0

Verification commands:

    GOTOOLCHAIN=local go1.27.5 test ./...
    GOTOOLCHAIN=local go1.27.5 test -race ./...
    GOTOOLCHAIN=local go1.27.5 run golang.org/x/vuln/cmd/govulncheck@latest ./...

Results:
- All Go tests passed.
- Race detector reported no race conditions.
- govulncheck reported: No vulnerabilities found.

### 6. Secret Search
A basic repository search was performed for terms including secret, password, and eyJ.

The search found expected test credentials, identifiers, documentation, and code references. This search is not a substitute for a dedicated secret scanner.

The Day 63 application requires JWT_SECRET from the environment and does not use a hardcoded fallback.

### 7. Remaining Risks and Limitations
- The in-memory rate limiter is limited to a single application process. Multiple instances require a shared rate-limiting solution.
- Production TLS, certificate configuration, and HSTS must be verified at the deployment layer.
- JWT secret rotation procedures should be established.
- A basic grep search cannot guarantee that the repository contains no exposed credentials.
- Security testing cannot guarantee the absence of undiscovered vulnerabilities.

### 8. Audit Conclusion
The Day 63 automated tests and race detector passed. The final govulncheck scan reported no known vulnerabilities.

The remaining deployment and operational risks listed above require attention before production deployment.
