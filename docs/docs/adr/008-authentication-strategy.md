# ADR-008: Authentication Strategy (JWT + Redis Session Store)

## Status: Accepted
## Date: 2026-03-19

## Context
We need a secure authentication system that handles both HTTP REST requests and long-lived WebSocket connections.

## Options Considered

### Option A: Stateless JWTs
- **Pros:** No database lookups for every request.
- **Cons:** Impossible to revoke a token immediately if a user is compromised.

### Option B: Session-based Auth (Cookies)
- **Pros:** Secure, easy to revoke.
- **Cons:** Harder to manage for non-browser clients (like CLI tools) and WebSockets.

### Option C: Hybrid JWT + Redis Blacklist
- **Pros:** Revocability + stateless performance.
- **Cons:** Slight increased complexity in token management.

## Decision
**JWT + Redis Session Store** — We will use JWTs for authentication, but store the unique session ID in Redis. This allows us to revoke sessions immediately (e.g., if an engineer's laptop is stolen during an incident) while maintaining the performance of identity assertion.

## Consequences
- Every WebSocket connection will be authenticated during the initial handshake.
- Tokens will be stored in `HttpOnly` cookies for the web frontend to mitigate XSS risks.
