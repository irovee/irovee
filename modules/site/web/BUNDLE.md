# Site Bundle Format v1 (normative)

The single contract between the site builder (OSS) and every renderer
(static OSS, dynamic EE, mobile EE). All renderers read the same
versioned bundle. Format drift fails CI on every side via shared
fixtures.

## Principles

- A bundle is fully self-contained: render needs no network, no
  database, no request context.
- Everything dynamic is EE-renderer territory by definition: if a
  block needs per-request computation (personalized pricing, live
  inventory), it is not representable in v1. The bundle holds static
  content + static data snapshots only.
- Renderers are pure functions: `bundle → HTML files` (static),
  `bundle + request → HTML` (dynamic), `bundle → app scaffold`
  (mobile). Same input, deterministic output per renderer.

## Layout (directory or `.sitebundle` zip — same tree)

```
bundle/
  manifest.json        # version, site meta, entry points
  theme.json           # tokens: colors, fonts, spacing, radii
  pages/
    <slug>.json        # ordered block list per page
  assets/
    manifest.json      # asset id → relative path + hash + mime
    <files...>         # images, fonts, icons (content-addressed)
  data/
    <key>.json         # static data snapshots (products, posts, …)
```

## Schemas

### manifest.json

```json
{
  "bundleVersion": 1,
  "site": { "name": "Demo Store", "defaultLocale": "en" },
  "entry": "home",
  "pages": ["home", "about"],
  "theme": "theme.json"
}
```

- `bundleVersion`: integer, currently `1`. Renderers reject unknown
  major versions with an explicit error, never best-effort.
- `entry`: slug of the home page. `pages`: all slugs, each with a
  matching `pages/<slug>.json`.

### theme.json

```json
{
  "colors": { "primary": "#1a56db", "surface": "#ffffff", "text": "#111111" },
  "fonts": { "body": "system-ui, sans-serif", "heading": "system-ui, sans-serif" },
  "spacing": { "unit": 8 },
  "radii": { "md": 8 }
}
```

Flat token map. No expressions, no references, no functions. Unknown
keys are ignored; missing keys fall back to renderer defaults.

### pages/<slug>.json

```json
{
  "slug": "home",
  "title": "Demo Store",
  "blocks": [
    { "type": "hero", "props": { "heading": "Hello", "sub": "World" } },
    { "type": "productGrid", "props": { "data": "products", "limit": 8 } }
  ]
}
```

- `blocks`: ordered list. `type`: renderer-known block name.
- `props`: JSON object. A `data` prop names a `data/<key>.json`
  snapshot (without extension) — the only dynamic-looking lookup,
  resolved at render time from the bundle itself.
- Unknown block types: static renderer emits an HTML comment
  placeholder (`<!-- unknown block: <type> -->`) and continues;
  never fails the page.

### Block catalogue v1 (closed set — renderers implement all)

`hero`, `text`, `image`, `productGrid`, `productCard`, `nav`,
`footer`, `cta`, `testimonial`, `faq`. Adding a block type is a
minor version bump with fixtures on both sides.

### assets/manifest.json

```json
{
  "logo": { "path": "assets/logo-abc123.png", "mime": "image/png", "hash": "abc123" }
}
```

Content-addressed filenames (`<name>-<hash>.<ext>`). Renderers serve
relative paths; no absolute URLs in v1.

### data/<key>.json

Arbitrary JSON arrays/objects snapshotted at export. Example
`data/products.json`: `[{ "id": "...", "name": "...", "price": ... }]`.
Snapshots are point-in-time; freshness is the exporter's concern.

## Versioning

- Major: breaking structural change (new required field, removed
  block). Renderers reject unknown majors explicitly.
- Minor: additive (new optional block type, new optional theme key).
  Old renderers ignore what they don't know.
- Fixture bundles in `web/render/fixtures/` pin each supported
  version. Both renderers run the fixtures in CI.

## What is NOT in v1 (explicitly EE or future)

Per-request data fetching, personalization, A/B variants, form
submission handling, search indexes, auth-gated pages. A v1 bundle
renders identically for every visitor.
