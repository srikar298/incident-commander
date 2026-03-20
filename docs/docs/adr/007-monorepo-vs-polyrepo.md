# ADR-007: Monorepo vs Polyrepo

## Status: Accepted
## Date: 2026-03-19

## Context
Incident Commander is composed of several components: a Go backend, a React frontend, documentation, and infrastructure scripts. We need a repository strategy that facilitates development speed and cross-component consistency.

## Options Considered

### Option A: Polyrepo (Multiple Repositories)
- **Pros:** Stronger isolation between components, smaller individual repo sizes.
- **Cons:** Extremely hard to manage cross-component changes (e.g., updating a shared API contract), requires complex CI/CD setup for synchronization.

### Option B: Monorepo
- **Pros:** Single source of truth, simplified dependency management, atomic commits across frontend and backend, easier CI/CD.
- **Cons:** Tooling complexity (e.g., Turborepo/Bazel), larger binary size if not managed correctly.

## Decision
**Monorepo** — because atomic changes across the stack (e.g., changing a WebSocket message type) are frequent in this stage of development. We will use a folder-based structure (currently leveraging a hybrid layout with a Go server and a React `web` folder).

## Consequences
- Requires a cohesive build system (shared `Makefile`).
- Must ensure that frontend and backend developers can work independently without being blocked by changes in unrelated folders.
