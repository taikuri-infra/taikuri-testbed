---
spec: SPEC-003
section: customer-endpoint
version: 2
deps: []
---

# Customer Endpoint

## Requirements

- R1: SHALL provide a GET /customers/{id} endpoint that returns a customer by id.
- R2: SHALL return a 404 JSON error body when the requested customer does not exist.
- R3: SHALL not include email addresses in the response to unauthenticated callers.
