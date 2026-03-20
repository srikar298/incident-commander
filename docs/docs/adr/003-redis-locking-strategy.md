# ADR-003: Redis for Distributed Locking

## Status: Accepted
## Date: 2026-03-19

## Context
Two engineers must not be able to claim the same action item simultaneously. We need a performant, distributed locking mechanism.

## Options Considered

### Option A: Redis (Redlock / SETNX)
- **Pros:** Sub-millisecond latency, simple `SETNX` (set if not exists) pattern, globally available in our stack.
- **Cons:** Theoretical edge cases during network partitions (addressed by Redlock).

### Option B: PostgreSQL Advisory Locks
- **Pros:** No extra infrastructure needed, strictly ACID.
- **Cons:** Slower than Redis, ties up database connections, harder to scale for high-frequency locks.

### Option C: ZooKeeper / Etcd
- **Pros:** Strongest consistency guarantees, designed for distributed coordination.
- **Cons:** High operational complexity, overkill for our current scale.

## Decision
**Redis** — specifically the `SETNX` pattern with a TTL. It provides the best latency-to-safety tradeoff for our "Mitigate" phase where engineers need instant feedback on action ownership. 

## Consequences
- Requires a reliable Redis connection; fallback to PostgreSQL-based pessimistic locking (with higher latency) should be considered for high-availability.
- Must ensure TTL (Time-To-Live) is managed to prevent deadlocks in case of server crashes.
