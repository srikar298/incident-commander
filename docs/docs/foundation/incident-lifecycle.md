---
sidebar_position: 2
---

# Incident Lifecycle

The gap we fill is the critical "Mitigate" phase where real-time coordination is key.

```text
                    THE INCIDENT LIFECYCLE
                    
 ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
 │          │    │          │    │          │    │          │    │          │
 │ DETECT   │───→│ TRIAGE   │───→│ MITIGATE │───→│ RESOLVE  │───→│ LEARN    │
 │          │    │          │    │          │    │          │    │          │
 └──────────┘    └──────────┘    └──────────┘    └──────────┘    └──────────┘
   Alert fires    Severity?       War room        Confirmed      Post-mortem
   Page sent      Impact?         Collaborate      stable         Action items
   Auto-detect    Who to page?    Coordinate       Comms sent     Prevent
                  Runbook?        Execute           All-clear     recurrence
                  
   ~2 min         ~5 min          ~20-60 min       ~10 min        ~1-5 days
   
 ◄──── EXISTING TOOLS HANDLE THIS WELL ────►
                           ◄──── THIS IS THE GAP WE FILL ────────────────►
                           ◄──── PRIMARY FOCUS ──►
```

## Phase-by-Phase Breakdown

### Phase 1: Detect
- Alert fires in tools like Datadog or PagerDuty.
- **Incident Commander Role:** Receive webhook and auto-create workspace.

### Phase 2: Triage
- First responder assesses severity and customer impact.
- **Incident Commander Role:** Auto-populate incident context and suggest severity.

### Phase 3: Mitigate ⭐ (Primary Focus)
- Engineers form hypotheses and test them.
- Actions are assigned and executed.
- **Incident Commander Role:** Real-time action board, hypothesis tracker, and live timeline.

### Phase 4: Resolve
- Incident confirmed stable and all-clear communications sent.
- **Incident Commander Role:** Resolution confirmation workflow and auto-summary.

### Phase 5: Learn
- Post-mortem is written and action items assigned.
- **Incident Commander Role:** Auto-generated timeline and pre-filled post-mortem template.
