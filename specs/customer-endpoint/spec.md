---
spec: SPEC-003
section: customer-endpoint
version: 1
deps: []
---

# Customer Endpoint

## Requirements

- R1: SHALL provide a GET /customers/{id} endpoint that returns a customer by id.
- R2: SHALL return a 404 status code when the requested customer is not found.
- R3: SHALL not include email addresses in the response to unauthenticated callers.
