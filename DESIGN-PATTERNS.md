# Irovee Design Patterns (normative)

Seven patterns. Every irovee module follows all seven. Extension
bindings plug in through the seams; they never reimplement these.

## P1. Path-Prefixed Monolith

One binary, one port (`:8080`). The URL path selects the module:
`/{module}/v1/...`. `Host` is never read for routing.

- Prefix == module name == schema name, lowercase.
- `/v1/` mandatory from day one; `/v2/` later without breakage.
- Each module serves its own `healthz`, `readyz`, `swagger/doc.json`.
- Collision-free by construction; CI enforces uniqueness.

## P2. Schema-per-Module, Zero References

One PostgreSQL database. One schema per module.

- Fully qualified tables (`sales.orders`). Module owns its migrations.
- No cross-schema FKs, joins, views, triggers, or procedures.
- Overlay constraint replacement (CONTRACT §5) preserves
  extractability: replacement constraints reference only own-schema
  columns plus the overlay column, never another schema.
- Cross-module links are plain `uuid` columns, no constraints.
- `pg_dump -n <schema>` is always complete and self-contained.

## P3. Framework-Coordinated Transactions (relay modes)

All cross-module state changes go through the framework coordinator:
`Begin(schema…) → Emit(tx, event) → Commit(tx)`. Modules declare intent;
the framework decides transport. Switching modes is configuration only —
no module code changes, ever.

| Mode | Origin scope | Handlers | Valid where |
|---|---|---|---|
| **`inline-joint` (OSS default)** | **N declared schemas + outbox, 1 RDBMS tx** | sync, post-commit | single DB only |
| `inline-immediate` | 1 schema + outbox, 1 tx | sync, post-commit | everywhere |
| `inline-deferred` | 1 schema + outbox, 1 tx | in-process pool, post-commit | everywhere |
| `inline-cron` | 1 schema + outbox, 1 tx | scheduler-driven | everywhere |
| `queue+saga` | 1 schema + outbox, 1 tx | broker + orchestrator | extension binding only |

- OSS default is `inline-joint`: true cross-schema atomicity inside one
  Postgres. Genuinely all-or-nothing across declared schemas.
- `inline-joint` guardrails: declared schema pairs only (startup
  validation fails undeclared pairs); same-database only (coordinator
  refuses joint mode against split databases); handlers still run as
  separate idempotent post-commit transactions; every joint-mode
  use-case is flagged in the registry so extraction cost stays visible;
  every joint-mode use-case ships a validated saga definition that
  executes when schemas separate (extension binding).
- Joint-mode approval is per use-case, not per schema pair.
- Every other mode keeps single-schema origin + outbox in one tx with
  at-least-once idempotent handlers.

## P4. Saga-Ready Use-Case

Each cross-module use-case declares steps + compensations alongside
the handler code.

- OSS: inert documentation; execution is inline and synchronous.
- Extension binding: a saga orchestrator may execute steps via a
  queue relay, compensating on failure. OSS ignores saga definitions
  beyond validation.
- Write the compensation first. If you cannot compensate a step,
  the use-case is not shippable.

## P5. Tenant-Blind Core + Extension Overlay

OSS code never names a tenant or a partner. There is no tenant
type, no partner type, no scoping context, no scoping column, no
scoping branch — the concepts do not exist in the OSS tree.

```
OSS:       request → use-case → repository → table (no tenant column)
Extension: request → edge → same use-case → decorated repository
           → same table + overlay column
```

- Migrations are layered: OSS creates business columns; an extension
  overlay (applied only in extended distributions) may add scoping
  columns, indexes, and policies. OSS itself never gains them.
- Entities are generated per profile from one resource definition:
  OSS = business fields + audit; extended profiles may embed
  additional scope.
- Repositories are decorated: an extension wraps the OSS store and
  injects its scoping predicates. The OSS store cannot see the wrapper.
- Cross-schema references are logical UUIDs only, never foreign keys.
  Decorators enforce registry existence + active status on writes;
  a scheduled reconciliation flags orphans for review (detect, never
  block).
- OSS CI fails any `tenant` or `partner` scoping symbol.
- Where both dimensions apply, ordering is tenant first, partner
  second: overlay columns, unique rescopes, decorator predicates,
  and edge resolution all follow this order.

## P6. ProviderRegistry with Local Defaults

External capabilities (storage, mail, gateways, LLM) are interfaces.

- OSS registers: filesystem storage, log-output mail, fake gateways,
  configurable OpenAI-compatible LLM endpoint.
- Extension bindings may register live providers (object storage,
  mail, gateways, routed LLM). OSS ships local defaults only.
- Modules call the registry. No direct SDK imports in module code.
  CI fails third-party provider SDKs in the irovee tree.

## P7. BillingMeter Allow-All

Every enforcement point calls `BillingMeter.Check(ctx, feature)`.

- OSS binding always allows. No plans, no counts, no blocks.
- An extension binding may meter usage and block on entitlement.
  OSS always allows.
- Gating logic lives in exactly one place per feature (the meter
  call site), so commercial policy never scatters through modules.

## Pattern interaction map

```
request → P1 (prefix route) → P7 (meter allow)
  → use-case → P2 (declared schemas) → P3 coordinator
    (joint tx by default; mode from config) → outbox row
  → P3 handlers (sync by default; mode from config)
  → P4 (saga inert in OSS) → P6 (local providers) → response
```

Relay mode (`inline-joint` default; `inline-immediate | inline-deferred
| inline-cron | queue+saga`) is framework configuration. Switching modes
changes no module code — the coordinator resolves the binding.
`queue+saga` resolves to an extension binding; all inline modes run
with no extension installed.
