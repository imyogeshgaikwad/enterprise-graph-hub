# EnterpriseGraph Hub

> A data integration and entity relationship platform — inspired by Capventis Glu architecture.

## What This Project Does

EnterpriseGraph Hub is a full-stack platform that:

- **Connects** disparate enterprise data sources (REST APIs, databases, file uploads)
- **Models** complex entity relationships in a graph database (Neo4j)
- **Exposes** a unified GraphQL API that clients query instead of hitting multiple systems
- **Pipelines** data through concurrent Go workers with rate-limiting and error handling
- **Visualises** the live entity graph in a React dashboard

This mirrors Capventis's core Glu product: *"connect, streamline, automate"* using Go, GraphQL, Graph DB, and TypeScript.

---

## Tech Stack

| Layer | Technology | Why |
|---|---|---|
| API Gateway | Go + GraphQL (gqlgen) | High-concurrency, type-safe schema |
| Graph Database | Neo4j (via Bolt driver) | Entity relationships as first-class citizens |
| Data Pipeline | Go goroutines + channels | Concurrent ingestion with back-pressure |
| Auth | JWT + OAuth2 | Secure service-to-service and user auth |
| Frontend | React + TypeScript | Interactive graph visualiser + dashboard |
| Cache | Redis (in-memory fallback) | ARC-style caching, reduces downstream load |

---

## Project Structure

```
enterprise-graph-hub/
├── backend/
│   ├── cmd/server/          # Entry point
│   ├── internal/
│   │   ├── graph/           # GraphQL schema + resolvers
│   │   ├── pipeline/        # Go concurrent data pipeline
│   │   ├── auth/            # JWT + OAuth2 middleware
│   │   └── api/             # REST endpoints (health, webhooks)
│   └── pkg/
│       ├── neo4j/           # Neo4j driver wrapper
│       └── cache/           # Adaptive cache layer
├── frontend/
│   └── src/
│       ├── components/
│       │   ├── dashboard/   # Metrics + pipeline status
│       │   ├── graph/       # Graph visualiser (D3 / vis.js)
│       │   └── pipeline/    # Pipeline config UI
│       ├── pages/           # Route pages
│       ├── hooks/           # GraphQL query hooks
│       └── lib/             # Apollo client setup
└── shared/
    └── schema.graphql       # Single source of truth schema
```

---

## Quick Start

```bash
# 1. Start Neo4j locally
docker run -p 7474:7474 -p 7687:7687 -e NEO4J_AUTH=neo4j/password neo4j:latest

# 2. Start the Go backend
cd backend
go mod tidy
go run cmd/server/main.go

# 3. Start the React frontend
cd frontend
npm install
npm run dev
```

---

## Key Design Decisions (Talk about these in interview)

1. **Why Graph DB over relational?** Entities like Organisations, People, Contracts, and Systems have complex many-to-many relationships. In a relational DB, this means expensive JOIN chains. In Neo4j, a traversal query finds all systems connected to a person in 2 hops — O(1) per relationship regardless of data size.

2. **Why GraphQL over REST?** Clients only request the fields they need. When Glu wraps multiple SaaS platforms, a single GraphQL query fans out concurrently to all of them and merges the result — no over-fetching, reduced network load.

3. **Why Go for the pipeline?** Go's goroutine model handles thousands of concurrent data streams cheaply. The pipeline uses a worker pool pattern with buffered channels — natural back-pressure when downstream systems are rate-limited.
