# ADR-002: Go for Backend & Real-time Services

## Status: Accepted
## Date: 2026-03-19

## Context
The backend must handle real-time coordination, high-concurrency WebSocket connections, and low-latency state synchronization.

## Options Considered

### Option A: Go
- **Pros:** High performance, low-level control over concurrency (Goroutines), strong SRE ecosystem fit, efficient for WebSocket fan-out.
- **Cons:** Less mature than Node.js for rapid prototype-to-product UI synchronization.

### Option B: Node.js (TypeScript)
- **Pros:** Rich ecosystem for real-time (Socket.io), rapid development, shared types with frontend.
- **Cons:** Single-threaded event loop can become a bottleneck for heavy CPU tasks or high-frequency state broadcasts.

### Option C: Rust
- **Pros:** Memory safety, extreme performance.
- **Cons:** Steeper learning curve, slower development speed for MVP phase.

## Decision
**Go** — selected for its superior concurrency model (CSP-based) which is perfect for managing thousands of independent incident "rooms" via Goroutines and channels. It also aligns with the standard toolset of the target user persona (SREs).

## Consequences
- Will require a robust implementation of standard WebSocket protocols (e.g., using `gorilla/websocket`).
- Need to ensure high-quality error handling and type safety in the absence of a shared TS/Node environment.
