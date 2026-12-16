# Irovee Contract Clarifications (normative companion to CONTRACT.md)

This document resolves ambiguities in `CONTRACT.md`.
On conflict, `CONTRACT.md` wins; on silence, this document decides.

## 1. Module readiness (pointer)

Per-module migration readiness is tracked outside OSS. Contributors
need only this: a module is irovee-compatible iff it satisfies
CONTRACT §10 (module portability).


## 2. Seam catalogue

Five seams. Each names an interface, its OSS binding, and the fact
that an extension binding may exist. Shared code calls the interface,
never an implementation. Extension contents are not described here.

| # | Seam | OSS binding | Extension |
|---|---|---|---|
| S1 | `ScopeProvider` | Single organization, fixed | May resolve multiple organizations |
| S2 | `BillingMeter` | Allow-all noop | May meter and enforce |
| S3 | `EventRelay` | `inline-joint` default (`inline-immediate/deferred/cron` selectable, config-only) | May publish to a broker with saga orchestration |
| S4 | `DomainRouter` | Ignored (`Host` never read) | May route by hostname |
| S5 | `ProviderRegistry` | Local/sandbox only (fs storage, log mail, fake gateways) | May register live providers |

## 3. Scope rule (hard) — OSS is single-organization

- Neither the word `tenant` nor the word `partner` (nor their
  equivalents: `org_id`, `workspace_id`, `customer_id`, `partner_id`,
  `partner_ref`, `reseller_id`, `storefront_id`) appears in OSS code,
  schemas, entities, DTOs, handlers, queries, events, tests, or
  migrations (this contract and its design docs excepted).
- Repository base classes apply no scoping. Developers write plain CRUD.
- An extension may add scoping (identity, overlays, decorators, edge
  resolution) outside the OSS tree. Shared module logic never names it.
  The OSS repository cannot see any wrapper placed around it.

## 4. Outbox column spec (hard)

Central `base.outbox`, one table for all modules:

```
id               uuid PK (v7)
schema           text  -- originating module schema
aggregate        text  -- aggregate name
type             text  -- event type, e.g. sales.order.placed
payload          jsonb -- event body, no cross-schema joins needed
idempotency_key  text UNIQUE -- re-delivery is a no-op
status           text  -- pending | claimed | done | failed
created_at       timestamptz
claimed_at       timestamptz NULL
```

Handlers filter by their schema/type of interest. Inline modes
execute them synchronously post-commit (or via pool/scheduler per
mode); `queue+saga` mode hands them to an extension binding.

## 5. Prefix registration procedure (hard)

1. Module declares `Name` (lowercase, == schema name).
2. Harness mounts it at `/{name}/v1/...` with its own `healthz`,
   `readyz`, `swagger/doc.json`.
3. CI registry check: exactly one owner per prefix; no root routes;
   no `Host`-based dispatch anywhere in the tree.

## 6. Milestones

- [x] Coordinator with all inline relay modes; `:8080` harness with
  prefix routing boots.
- [ ] Modules land one by one, harness green each.
- [ ] Extension bindings mature behind S1–S5 without touching modules.

## 7. Migration sequencing (hard)

- One runner owns ordering across both trees per module: OSS
  `db/migrations/*.up.sql` first, then extension `db/overlays/*.up.sql`.
- Both record into one `schema_migrations` table with a `source`
  column (`oss` | `ee-overlay`).
- Overlay statements are validated against the §5 allowlist
  (`ADD COLUMN`, `CREATE INDEX`, paired `DROP+ADD CONSTRAINT` only).
  Anything else fails before any DDL runs.
- An overlay referencing a table or column that does not exist yet
  fails loudly — this is the OSS-first guarantee.
- OSS boots skip overlays entirely; extension boots require OSS
  migrations green first.
- Each tree declares the counterpart version it was proven against;
  the runner refuses version skew.
