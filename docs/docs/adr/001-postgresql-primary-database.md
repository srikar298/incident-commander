# ADR-001: PostgreSQL as Primary Database

## Status: Accepted
## Date: 2026-03-19

## Context
We need a primary database for storing incidents, actions, timeline events, and user data. The key requirements are:
- Strong consistency for action ownership.
- ACID transactions for state changes.
- Efficient time-range queries for timeline.
- JSON flexibility for event payloads.

## Options Considered

### Option A: PostgreSQL
- **Pros:** ACID transactions with serializable isolation, JSONB for flexible payloads, battle-tested row-level locking.
- **Cons:** Horizontal scaling requires more effort (Citus/Sharding).

### Option B: MongoDB
- **Pros:** Flexible schema, native horizontal scaling.
- **Cons:** Weaker consistency guarantees by default, lacks true ACID across multiple collections (for complex incident state).

### Option C: CockroachDB
- **Pros:** Distributed SQL with strong consistency and horizontal scaling.
- **Cons:** Higher operational complexity and latency for single-node operations.

## Decision
**PostgreSQL** — because our primary requirement is **strong consistency** for critical operations like action claiming and severity changes. PostgreSQL's serializable isolation level and row-level locking directly solve our coordination challenges.

## Consequences
- Must manage connection pooling carefully (`pgx` implementation).
- Must design a robust indexing strategy upfront for timeline performance.
- Optimization required if concurrent incidents exceeds single-node capacity (~10K).
