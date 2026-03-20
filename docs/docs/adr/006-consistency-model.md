# ADR-006: Hybrid Consistency Model

## Status: Accepted
## Date: 2026-03-19

## Context
Different types of data in Incident Commander have different consistency requirements. Forcing strong consistency on everything would kill performance, while eventual consistency on everything would create race conditions in critical ops.

## Decision
We will use a **Hybrid Consistency Model**:

1.  **Linearizable (Strong)**: For Action Ownership and Severity Changes. 
    - *Implementation:* Redis Distributed Locks + PostgreSQL ACID transactions.
    - *Why:* Prevents two people from "claiming" the same task.
2.  **Sequential (Ordered)**: For the Timeline.
    - *Implementation:* PostgreSQL `BIGSERIAL` sequence numbers.
    - *Why:* Ensures everyone sees the same history of events in the same order.
3.  **Causal/Eventual**: For Presence and Chat.
    - *Implementation:* Redis Pub/Sub + WebSocket broadcasts.
    - *Why:* Low latency is more important than perfect instantaneous agreement on who is "online".

## Consequences
- Application logic must be aware of these boundaries.
- The Real-Time Sync Engine must handle message delivery guarantees (ACKs and sequence numbers) to maintain sequential consistency for clients.
