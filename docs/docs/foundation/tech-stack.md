---
sidebar_position: 7
---

# Tech Stack

The chosen tools for a robust, performant, and maintainable system.

## Backend (Go)
- **Framework:** Gin (REST/Web) + `gorilla/websocket`.
- **Database:** PostgreSQL (Primary source of truth).
- **Cache/Locks:** Redis (Pub/Sub, Distributed Locks, Presence).
- **Architecture:** Clean Architecture / DDD.

## Frontend (React)
- **Framework:** Vite + TypeScript + React 18.
- **Styling:** TailwindCSS + `shadcn/ui`.
- **State Mgmt:** Zustand + React Query.
- **WebSockets:** Standard browser `WebSocket` with a custom sync layer.

## Infrastructure
- **Development:** Docker + Docker Compose.
- **Migrations:** `golang-migrate`.
- **Metrics:** Prometheus.
