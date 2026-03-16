# Architecture — Incident Commander

## Overview

Incident Commander is a real-time incident response collaboration
platform designed for SREs and on-call engineers. It provides a
shared workspace where multiple engineers can coordinate mitigation
actions with strong consistency and low-latency guarantees.

## System Architecture

```text
                ┌─────────────┐
                │   Clients   │
                │ React + WS  │
                └──────┬──────┘
                       │
                ┌──────▼──────┐
                │  API Server │
                │   (Go)      │
                │             │
                │ REST + WS   │
                └──┬───────┬──┘
                   │       │
          ┌────────▼──┐ ┌─▼─────────┐
          │ PostgreSQL│ │   Redis    │
          │           │ │            │
          │ • Data    │ │ • Locks    │
          │ • Events  │ │ • Pub/Sub  │
          │ • Truth   │ │ • Presence │
          └───────────┘ └────────────┘
```

## Key Design Decisions

See [docs/adr/](docs/adr/) for detailed Architecture Decision Records.

### Consistency Model

We use a **hybrid consistency model** — different data types
receive different consistency guarantees based on their
safety requirements:

| Data Type | Consistency Level | Mechanism |
|---|---|---|
| Action ownership | Linearizable | Redis distributed locks |
| Severity/Status | Sequential | PostgreSQL serializable txns |
| Timeline events | Causal | Monotonic sequence numbers |
| Presence | Eventual | Redis sorted sets with TTL |

### Why This Matters

During a production incident, if two engineers both believe
they own the same action, they may take conflicting
mitigation steps — making the incident worse. Linearizable
consistency for action ownership prevents this.

## Technology Choices

| Component | Technology | Rationale |
|---|---|---|
| Backend | Go | Goroutine concurrency, SRE ecosystem fit |
| Frontend | React + TypeScript | Rich real-time UI |
| Database | PostgreSQL | ACID, JSONB, battle-tested |
| Cache/Lock | Redis | Sub-ms locking, pub/sub |
| WebSocket | gorilla/websocket | Low-level control |
| Metrics | Prometheus | SRE standard |

## Data Flow

### Action Claim (Critical Path)

1. Client sends `CLAIM_ACTION` via WebSocket
2. Server acquires Redis distributed lock on action ID
3. Server reads action from PostgreSQL
4. Domain entity validates claim (not already claimed)
5. Server writes updated action to PostgreSQL (optimistic lock)
6. Server appends timeline event
7. Server broadcasts state change via Redis Pub/Sub
8. All connected clients receive update
9. Server releases Redis lock

Latency target: < 50ms end-to-end
