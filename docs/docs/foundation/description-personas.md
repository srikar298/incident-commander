---
sidebar_position: 1
---

# User Personas

Who are the humans in an incident?

## Incident Response Room Roles

```text
┌─────────────────────────────────────────────────────────────────┐
│                    INCIDENT RESPONSE ROOM                       │
│                                                                 │
│  👤 INCIDENT COMMANDER (IC)                                     │
│  │  "I need to know what's happening, who's doing what,         │
│  │   and make decisions FAST"                                   │
│  │                                                              │
│  👤 ON-CALL RESPONDER (Primary)                                 │
│  │  "I got paged at 3AM. I need runbooks, context,              │
│  │   and to tell people what I'm doing"                         │
│  │                                                              │
│  👤 SUBJECT MATTER EXPERT (SME)                                 │
│  │  "I was pulled in 20 mins late. What happened?               │
│  │   What's been tried? Where do I focus?"                      │
│  │                                                              │
│  👤 COMMUNICATIONS LEAD                                         │
│  │  "I need to update stakeholders and status page               │
│  │   without interrupting engineers"                            │
│  │                                                              │
│  👤 ENGINEERING MANAGER / VP (Observer)                          │
│  │  "I need visibility. Is this handled? Do we need             │
│  │   to escalate? Don't want to add noise."                     │
│  │                                                              │
│  👤 SCRIBE (often forgotten, often nobody)                      │
│     "I'm supposed to document everything in real-time            │
│      but I can't keep up"                                       │
└─────────────────────────────────────────────────────────────────┘
```

---

## 👤 Incident Commander (IC)

**Background:**
- Senior SRE or rotating role among senior engineers.
- Responsible for orchestrating the response, NOT fixing the issue.
- Must maintain situational awareness across all workstreams.

**Today's Pain Points:**
- ❌ No dashboard showing current state of all actions.
- ❌ Can't see if two people are working on the same thing.
- ❌ Status updates get buried in Slack noise.
- ❌ New joiners ask "what's happening?" — IC must repeat context.

**Mission:**
- ✅ Single dashboard: severity, impact, timeline, active actions.
- ✅ Real-time view of who's working on what.
- ✅ Automated context summary for new joiners.

---

## 👤 On-Call Responder (First Responder)

**Background:**
- Could be junior or senior engineer.
- Gets paged at any hour (often sleep-deprived).
- First to investigate, triage, and attempt mitigation.

**Today's Pain Points:**
- ❌ Runbooks are outdated or hard to find at 3AM.
- ❌ No way to "show my work" in real-time to others.
- ❌ When help arrives, must re-explain everything.

**Mission:**
- ✅ Alert → Platform auto-opens incident workspace.
- ✅ Relevant runbook auto-attached.
- ✅ "Action stream" — log activities as they happen.

---

## 👤 Subject Matter Expert (Late Joiner)

**Background:**
- Deep expertise in a specific system (database, networking, etc.).
- Pulled in 10-30 minutes after incident starts.
- Has ZERO context when they join.

**Today's Pain Points:**
- ❌ Scrolling through Slack wastes 10-15 minutes.
- ❌ Asking for catchup interrupts people doing work.
- ❌ Might duplicate investigation already done.

**Mission:**
- ✅ "Catchup view" — auto-generated summary when joining.
- ✅ Timeline of events, actions taken, hypotheses tested.
- ✅ Immediately see unclaimed action items.

---

## 👤 Communications Lead

**Needs:**
- ✅ real-time severity and impact summary.
- ✅ Template-based status page updates.
- ✅ View-only mode for status monitoring.

---

## 👤 Observer (Manager/VP)

**Needs:**
- ✅ Read-only dashboard with current severity and ETA.
- ✅ Escalation notifications.
- ✅ Zero ability to accidentally interfere.
