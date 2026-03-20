# ADR-005: CRDT Choice — Y.js for Collaborative Notes

## Status: Accepted
## Date: 2026-03-19

## Context
Incident response requires collaborative note-taking where multiple responders edit the same document simultaneously without merge conflicts.

## Options Considered

### Option A: Operational Transformation (OT)
- **Pros:** Used by Google Docs, very efficient for text.
- **Cons:** Extremely complex to implement, requires a central server to coordinate every single character change.

### Option B: Y.js (CRDT)
- **Pros:** Peer-to-peer capable, handles offline edits gracefully, mature ecosystem (y-websocket, y-indexeddb), predictable conflict resolution.
- **Cons:** Higher memory overhead for long documents (managed by delta encoding).

### Option C: Automerge (CRDT)
- **Pros:** Very strong JSON support, good for complex nested states.
- **Cons:** Historically slower performance than Y.js for large text documents.

## Decision
**Y.js** — due to its industry-standard performance and excellent integration with existing rich-text editors (ProseMirror, Quill). It provides the "low-latency coordination" required for the Mitigate phase.

## Consequences
- Requires a Y.js websocket provider on the backend.
- We will store the binary document "updates" in PostgreSQL to persist the collaborative state between sessions.
