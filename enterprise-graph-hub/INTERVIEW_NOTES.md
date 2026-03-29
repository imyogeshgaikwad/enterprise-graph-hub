# Interview Talking Points
## What to say about each part of this project in the Capventis interview

---

## The Big Picture — Lead With This

> "I built a data integration and entity relationship platform that mirrors what
> Glu does — connecting disparate enterprise systems, modelling their relationships
> in a graph database, and exposing a unified GraphQL API. The stack is Go for
> the backend pipeline, Neo4j for the graph, GraphQL for the API layer,
> and React/TypeScript for the dashboard."

That one sentence maps directly to Capventis's own language:
- "connecting disparate systems" → Glu's Connect module
- "graph database" → their required skill
- "unified GraphQL API" → Glu's native GraphQL interface
- "Go pipeline" → their automation engine written in Go

---

## File-by-File Talking Points

### `shared/schema.graphql` — Lead with this in any GraphQL question

**What to say:**
> "The schema is the single source of truth. Every entity — Organisation, Person,
> System, Contract — is a graph node. The relationships between them are edges
> in Neo4j, not foreign keys. The reason GraphQL works so well here is that a
> client can ask for an Organisation and get its connected Systems, People, and
> Contracts in one query — the resolver fans out into Neo4j traversals concurrently."

**Key design decision to mention:**
The Subscription type — `pipelineJobUpdated` — gives real-time pipeline status
over WebSocket. This mirrors Glu's service dashboard that shows live automation health.

---

### `backend/pkg/neo4j/driver.go` — Use for graph DB questions

**What to say:**
> "I wrapped the Neo4j Go driver with three key helpers. `CreateNode` uses MERGE
> not CREATE — so it's idempotent, safe to call multiple times. `CreateRelationship`
> makes edges first-class — EMPLOYS, USES, CONNECTS_TO are stored as typed
> relationships, not junction tables. And `TraverseConnected` is the showcase —
> it finds all Systems reachable from an Organisation in N hops. In SQL that's
> a recursive CTE that gets expensive fast. In Neo4j it's O(connections), not
> O(table size)."

**If asked about Cypher:**
> "The shortest path query uses Neo4j's built-in `shortestPath()` function.
> A use case for Capventis would be: a compliance officer asks 'how is this
> external supplier connected to our internal finance system?' — the graph
> answers that in milliseconds."

---

### `backend/internal/pipeline/pipeline.go` — Use for Go concurrency questions

**What to say:**
> "The pipeline uses a worker pool pattern — configurable number of goroutines
> all reading from a single buffered input channel. This gives natural back-pressure:
> if the workers can't keep up, the channel fills and the producer blocks —
> no unbounded memory growth. The rate limiter is a shared time.Ticker — every
> worker has to receive a tick before processing a record, so throughput is
> capped globally at the configured limit."

**Key things to name-drop:**
- `sync.WaitGroup` — clean shutdown
- `sync.Map` — concurrent job state tracking without a mutex
- `atomic.AddInt64` — lock-free counter increments for progress tracking
- Exponential backoff on retry — same pattern Glu uses for handling cloud rate limits

**If asked "why Go for this?":**
> "Goroutines are cheap — under 10KB each versus megabytes for OS threads.
> With 10 workers processing 500 records/second each, you'd need 10 goroutines.
> In Java you'd need 10 threads with much higher memory overhead. And Go's
> channel model makes the data flow explicit and readable — you can see exactly
> where back-pressure happens."

---

### `backend/internal/auth/middleware.go` — Use for security questions

**What to say:**
> "I explicitly specify `HS256` as the signing method and reject anything else.
> This prevents the JWT algorithm confusion attack — where an attacker passes
> `alg: none` or switches to RS256 and signs with the public key. Access tokens
> are 15 minutes, which limits the blast radius of a leaked token. The `RegisteredClaims`
> includes Issuer and Audience validation — a token issued for service A can't
> be replayed against service B."

**OWASP items to mention naturally:**
- Algorithm pinning (A02: Cryptographic Failures)
- Short token lifetime
- Bearer token extraction with no fallback to query params (avoids logging exposure)

---

### `backend/internal/graph/resolvers.go` — Use for GraphQL resolver questions

**What to say:**
> "The Organisation resolver uses a cache-aside pattern — check Redis first,
> fall back to Neo4j, then cache the result for 5 minutes. Cache invalidation
> happens on mutations. The `ConnectSystems` mutation creates three things
> atomically: a DataFlow node, a PRODUCES edge from source, and a FLOWS_TO edge
> to target. This mirrors exactly what Glu does when you wire two systems together."

---

### `backend/pkg/neo4j/seed.cypher` — Use to demonstrate graph thinking

**What to say:**
> "The seed data models a realistic enterprise scenario — a parent organisation
> with two subsidiaries, a management hierarchy in People, and five connected
> systems with data flows between them. The interesting query at the bottom
> finds the shortest path between an analyst in the Irish subsidiary and the
> Salesforce CRM — it traverses: analyst → Acme Ireland → Acme Corp → CRM.
> That relationship chain didn't exist explicitly — the graph inferred it."

---

### `frontend/src/components/graph/GraphVisualiser.tsx` — Visual demo

**What to say:**
> "The graph visualiser uses vis-network — the same library used in Neo4j
> Browser. Nodes are colour-coded by type: purple for Organisations, green for
> People, orange for Systems. The physics engine runs a force-directed layout
> so connected entities cluster together naturally. Clicking a node surfaces it
> to the parent component via a callback — so the dashboard can show contextual
> data for whatever entity you select."

---

### `frontend/src/components/dashboard/PipelineDashboard.tsx` — Real-time

**What to say:**
> "Each job row has a live GraphQL subscription — `pipelineJobUpdated` — so
> the progress bar and record counts update in real time without polling.
> This is the same kind of dashboard Glu provides for its automation services.
> The subscription falls back gracefully if WebSocket isn't available."

---

## The One Question You Must Be Ready For

> "Why did you build this? What problem does it solve?"

**Answer:**
> "I was reading about what Capventis Glu does — connecting enterprise systems,
> modelling data relationships, exposing a unified API. I'd used graph databases
> before for entity modelling and I'd built Go pipelines for data ingestion, but
> I'd never combined them in a project that reflected real enterprise integration
> challenges. Building this made me think hard about the exact problems Glu solves —
> why graph over relational for connected entity data, why GraphQL for a unified
> interface over multiple systems, why Go's concurrency model for rate-limited
> pipeline work. I wanted to walk into this interview having built something I
> could talk about concretely, not just in theory."
