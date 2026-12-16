# Irovee

Irovee is a free, open-source, single-tenant application platform. Download
it, run one command, and build anything on it — a CRM, a school system, a
clinic manager, a shop backend.

One deployment serves one organization. One binary on `:8080`, one
PostgreSQL database with one schema per module, zero infrastructure beyond
that. Every feature is fully enabled, unconditionally: no tenants, no
billing, no queues, no domain routing.

Read [`CONTRACT.md`](./CONTRACT.md) for the normative rules. Everything
below is a summary; the contract wins on any conflict.

## Quickstart

```sh
git clone https://github.com/irovee/irovee.git && cd irovee
./local-setup.sh
# seeded app running at http://localhost:8080
```

Module endpoints live under their own prefix from day one:

```
:8080/sales/v1/orders
:8080/hr/v1/employees
:8080/school/v1/students
```

## Layout

- `app/` — harness: prefix router mount, coordinator wiring,
  scheduler boot.
- `modules/<vertical>/` — resource defs, use-cases, handlers.
- `db/migrations/` — one schema per module + central `base.outbox`.
- `CONTRACT.md`, `CONTRACT-CLARIFICATIONS.md`, `DESIGN-PATTERNS.md`
  — normative contracts and design docs.

## Build your first module

1. Define the resource (fields, validations) in the module's resource
   definition source.
2. Generate CRUD (entity, repository, use-case, handler, routes).
3. Register the module's `/{module}/v1/...` prefix and its schema
   migrations.
4. Boot the harness; your module serves alongside the rest on `:8080`.

A module is irovee-compatible only if it boots and passes its tests
inside this harness alone — no outside imports, no tenant branching,
no queues, no billing, no cross-schema references (see contract
sections 3, 4, and 10).

## How it scales later

Cross-module effects go through a central outbox (`base.outbox`) with
idempotent handlers, coordinated by the framework (`starter-base`).
Default relay mode is `inline-joint`: true cross-schema atomicity inside
one Postgres. Deploy the same code as microservices and the handlers
become saga steps with compensations. No module rewrite; only the relay
configuration changes.

## Beyond single-organization use?

Extension bindings can add capabilities (multi-organization support,
metering, queue-backed sagas, hostname routing, live providers) through
the five seams in CONTRACT §11 — without touching your modules.

Depends on `github.com/irovee/starter-base` only.

License: Apache-2.0.
