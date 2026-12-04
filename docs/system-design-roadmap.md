# Apex Motors system-design roadmap

The current service is intentionally a small Go monolith. That is a useful
starting point: the HTTP boundary, authentication, domain logic, and storage
can be understood before distributed infrastructure is introduced.

## Target production shape

```text
Browser / API client
        |
   Go API service  ---- PostgreSQL (system of record)
        |
        +---- Redis (cache, rate limits, short-lived jobs)
        |
        +---- Kafka (durable domain events)
                         |
                  Go worker services
                         |
                  Email, search, analytics
```

## Redis and Kafka responsibilities

- Redis is for fast, expiring state: rate-limit counters, cache entries,
  idempotency keys, and a short-lived job queue.
- Kafka is for durable append-only events such as `car.listed`, `car.deleted`,
  and `valuation.created`. Consumers must be idempotent because delivery is
  normally at-least-once.
- PostgreSQL should remain the source of truth. Redis and Kafka are not a
  replacement for transactional persistence.
- The API should publish an event using an outbox transaction. A relay worker
  reads committed outbox rows and publishes them to Kafka, avoiding the
  dual-write failure where the database succeeds but event publication fails.

## Celery decision under the Go-only constraint

Celery is a Python task-queue framework, so adding it would introduce a second
application runtime. The Go-native equivalent for this project is a dedicated
worker binary that consumes Redis jobs, retries with backoff, and publishes
Kafka events. The concepts map directly:

| Celery concept | Go architecture equivalent |
| --- | --- |
| task | typed Go job handler |
| broker | Redis or Kafka |
| worker | separate Go process |
| retry/countdown | backoff policy plus retry metadata |
| result backend | PostgreSQL or Redis, depending on retention needs |

If Python interoperability becomes a real requirement later, run Celery as a
separate bounded service with an explicit contract; do not embed it in the Go
API process.

## Suggested implementation sequence

1. Replace the in-memory car store with PostgreSQL repositories and migrations.
2. Add Redis-backed rate limiting and cache-aside reads.
3. Add an outbox table and a Go relay that publishes Kafka events.
4. Add a Go worker binary with retry, dead-letter, and idempotency handling.
5. Add readiness checks, metrics, tracing, structured logs, and load tests.
6. Split services only when measured load or ownership boundaries justify it.

The repository currently provides local Redis and Kafka containers so these
boundaries can be learned incrementally without prematurely distributing the
core domain logic.
