---
sidebar_position: 4
---

# System Architecture

The heart of the system is a Real-time Sync Engine that ensures all participants see the same state with low latency.

## High-Level Diagram

```text
┌─────────────────────────────┐
│          CLIENTS            │
│  React (Web) / PWA (Mobile) │
└──────────────┬──────────────┘
               │ WebSocket + REST
┌──────────────▼──────────────┐
│        API GATEWAY          │
│ (Auth, Rate Limit, Routing) │
└──────────────┬──────────────┘
               │
┌──────────────▼──────────────┐
│        CORE SERVICES        │
│    (Incident, Real-time     │
│  Sync Engine, Action, etc.) │
└──────────────┬──────────────┘
               │
┌──────────────▼──────────────┐
│         DATA LAYER          │
│ PostgreSQL / Redis / Kafka  │
└─────────────────────────────┘
```

## Real-Time Sync Engine

What makes this project unique is its real-time engine:
- **Connection Manager:** Handles WebSocket lifecycles and heartbeats.
- **Room Manager:** Tracks presence per incident "room".
- **State Manager:** Manages Linearizable operations via Redis and CRDTs for shared text.
- **Broadcast Engine:** Fans out state changes to all clients with delta compression.

## Action Claim Flow

1. Engineer A sends `CLAIM_ACTION` via WebSocket.
2. Server acquires a **Redis Distributed Lock** on the action ID.
3. Server updates PostgreSQL to set the owner (ensures persistence).
4. Server broadcasts the updated state to all clients.
5. Engineer A receives confirmation; Engineer B sees "Already Claimed".
