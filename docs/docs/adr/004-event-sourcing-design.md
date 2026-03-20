# ADR-004: Event Sourcing for Timeline

## Status: Accepted
## Date: 2026-03-19

## Context
During an incident, the "Timeline" is the most critical record for both real-time coordination and post-mortem review. We need a way to reconstruct the exact state of an incident at any point in time.

## Options Considered

### Option A: State-only Storage
- **Pros:** Simpler schema, updates are fast.
- **Cons:** Loss of historical context (e.g., who changed the severity and when), harder to generate audit trails.

### Option B: Event Sourcing
- **Pros:** Full audit log, ability to "rewind" state, perfect for rebuilding timeline UI, enables decoupled event-driven reactions (e.g., triggering a Slack notification on severity change).
- **Cons:** More complex queries, requires ordering guarantees (Sequence IDs).

### Option C: Change Data Capture (CDC)
- **Pros:** Non-intrusive to application logic.
- **Cons:** Harder to map raw DB changes back to meaningful domain events (like "Incident Escalated").

## Decision
**Event Sourcing** (Hybrid) — We will store the *current state* in `incidents` and `actions` for fast reads, but every state change MUST emit a `timeline_event`. This "Source of Truth" for history ensures we have a professional-grade audit trail.

## Consequences
- Every domain service must ensure an event is appended to the timeline whenever state changes (Atomic Transaction).
- Timeline reconstruction will use the `sequence_num` and `created_at` for deterministic ordering.
