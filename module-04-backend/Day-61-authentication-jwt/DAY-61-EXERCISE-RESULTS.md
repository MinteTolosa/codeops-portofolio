# Day 61 — Login Timing Experiment

## Objective

Compare login response times for an unknown phone number and an
incorrect password to check whether both failure cases behave similarly.

## Test method

- Endpoint: POST /v1/auth/login
- Requests per case: 100
- Unknown phone: 100 requests
- Wrong password: 100 requests

## Results

| Measurement | Unknown phone | Wrong password |
|---|---:|---:|
| Average response time | 85.30 ms | 83.21 ms |
| HTTP status | 401 | 401 |

**Difference between averages:** 2.09 ms

## Conclusion

Both failure cases returned HTTP 401 and had similar average response
times, satisfying the exercise's timing-comparison criterion.

This is an observed result from the test environment, not a guarantee
that response times will always be identical.
