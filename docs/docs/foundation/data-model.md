---
sidebar_position: 5
---

# Data Model

The core entities that drive the incident response lifecycle.

## Core Schema

### Incident
Primary entity representing the failure event.
- **id:** UUID
- **severity:** SEV1-4
- **status:** (Detected, Triaging, Mitigating, Resolved, Post-Mortem)
- **started_at/resolved_at:** Time stamps
- **version:** For optimistic locking

### Action item
Individual tasks within an incident.
- **incident_id:** FK to Incident
- **status:** (Proposed, Claimed, In Progress, Completed, Abandoned)
- **owner_id:** FK to User (Nullable until claimed)
- **claimed_at:** When the action was claimed

### Timeline Event
Continuous log of activities.
- **incident_id:** FK to Incident
- **event_type:** (Severity change, Action claimed, Note added, etc.)
- **actor_id:** FK to User
- **sequence_num:** Monotonic ordering within the incident

### Hypothesis & Decision Log
- **Hypothesis:** Track what's being tested and ruled out.
- **Decision Log:** Permanent record of key decisions and their rationale.
