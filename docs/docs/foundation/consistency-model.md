---
sidebar_position: 3
---

# Consistency Model

Consistency is the most critical technical decision for this project. In high-stakes incident response, coordination failures (like two people unknowingly restarting the same database) can make an incident much worse.

## Why Consistency Matters

```text
WITHOUT CONSISTENCY:
  Engineer A vs Engineer B both claim Action #42 simultaneously.
  Both think they own it → Both start restart → 💥 PRODUCTION FAILURE 💥

WITH STRONG CONSISTENCY:
  A claims → A gets ownership.
  B claims → "Already claimed by A".
  ✅ CLEAR OWNERSHIP ✅
```

## Hybrid Consistency Approach

We apply different consistency levels based on data type requirements:

| Data Type | Consistency Level | Mechanism | Why |
| :--- | :--- | :--- | :--- |
| **Action ownership**| **Linearizable** | Redis Distributed Locks | Safety critical; must never have two owners. |
| **Severity Changes** | **Linearizable** | PostgreSQL Serialized transactions | Everyone must see the same severity at the same time. |
| **Incident State** | **Sequential** | Monotonic ordering | State transitions (open → resolved) must be ordered. |
| **Timeline Entries**| **Causal** | Causal ordering | Order matters but a slight delay is acceptable. |
| **Presence** | **Eventual** | Redis Sorted Sets with TTL | "Who's online" can lag slightly. |
| **Shared Notes** | **CRDT-based** | Y.js / Automerge | Concurrent edits must merge without conflicts (V2). |

## Consistency Spectrum

```text
WEAK ◄─────────────────────────────────────────────────► STRONG

Eventual          Causal            Sequential        Linearizable
Consistency       Consistency       Consistency       Consistency

"All replicas     "If A causes B,   "All users see    "Behaves as if
will converge     everyone sees     operations in     there's a single
eventually"       A before B"       the same order"   copy of data"
```
