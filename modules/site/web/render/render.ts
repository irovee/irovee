// Static renderer v1: bundle → static HTML files. Pure function of
// the bundle directory. No network, no database, no request context.
// Unknown blocks become HTML comments, never failures.
import { readFileSync, writeFileSync, mkdirSync, readdirSync, existsSync } from "node:fs";
import { join } from "node:path";

export interface BundleManifest {
  bundleVersion: number;
  site: { name: string; defaultLocale: string };
  entry: string;
  pages: string[];
  theme: string;
}

export interface PageDoc {
  slug: string;
  title: string;
  blocks: Array<{ type: string; props?: Record<string, unknown> }>;
}

function esc(s: unknown): string {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function renderBlock(
  type: string,
  props: Record<string, unknown>,
  data: Record<string, unknown>,
  assets: Record<string, { path: string }>,
): string {
  const p = props ?? {};
  switch (type) {
    case "hero":
      return `<section class="hero"><h1>${esc(p.heading)}</h1><p>${esc(p.sub)}</p></section>`;
    case "text":
      return `<section class="text"><p>${esc(p.body)}</p></section>`;
    case "image": {
      const a = assets[String(p.asset ?? "")];
      const src = a ? esc(a.path) : "";
      return `<section class="image"><img src="${src}" alt="${esc(p.alt)}" /></section>`;
    }
    case "nav":
      return `<nav class="nav"><span>${esc(p.brand)}</span></nav>`;
    case "footer":
      return `<footer class="footer"><span>${esc(p.note)}</span></footer>`;
    case "cta":
      return `<section class="cta"><a href="${esc(p.href ?? "#")}">${esc(p.label)}</a></section>`;
    case "testimonial":
      return `<section class="testimonial"><blockquote>${esc(p.quote)}</blockquote><cite>${esc(p.author)}</cite></section>`;
    case "faq": {
      const items = Array.isArray(p.items) ? p.items : [];
      const lis = items
        .map((it) => {
          const q = typeof it === "object" && it !== null ? (it as Record<string, unknown>) : {};
          return `<details><summary>${esc(q.q)}</summary><p>${esc(q.a)}</p></details>`;
        })
        .join("");
      return `<section class="faq">${lis}</section>`;
    }
    case "productGrid":
    case "productCard": {
      const rows = Array.isArray(data[String(p.data ?? "")]) ? (data[String(p.data ?? "")] as Array<Record<string, unknown>>) : [];
      const limit = typeof p.limit === "number" ? p.limit : rows.length;
      const cards = rows
        .slice(0, limit)
        .map((r) => `<article class="product"><h3>${esc(r.name)}</h3><p>${esc(r.price)}</p></article>`)
        .join("");
      return `<section class="products">${cards}</section>`;
    }
    default:
      return `<!-- unknown block: ${esc(type)} -->`;
  }
}

function themeCss(theme: Record<string, unknown>): string {
  const colors = (theme.colors ?? {}) as Record<string, string>;
  const fonts = (theme.fonts ?? {}) as Record<string, string>;
  return `:root{--primary:${colors.primary ?? "#1a56db"};--surface:${colors.surface ?? "#ffffff"};--text:${colors.text ?? "#111111"};--font-body:${fonts.body ?? "system-ui, sans-serif"};}body{font-family:var(--font-body);color:var(--text);background:var(--surface);margin:0;}`;
}

export function renderPage(
  manifest: BundleManifest,
  theme: Record<string, unknown>,
  page: PageDoc,
  data: Record<string, unknown>,
  assets: Record<string, { path: string }>,
): string {
  const body = page.blocks.map((b) => renderBlock(b.type, (b.props ?? {}) as Record<string, unknown>, data, assets)).join("\n");
  return `<!DOCTYPE html><html lang="${esc(manifest.site.defaultLocale)}"><head><meta charset="utf-8" /><meta name="viewport" content="width=device-width, initial-scale=1" /><title>${esc(page.title)}</title><style>${themeCss(theme)}</style></head><body>${body}</body></html>`;
}

function readJson(dir: string, ...rel: string[]): Record<string, unknown> {
  return JSON.parse(readFileSync(join(dir, ...rel), "utf8")) as Record<string, unknown>;
}

export function renderBundle(bundleDir: string, outDir: string): string[] {
  if (readJson(bundleDir, "manifest.json").bundleVersion as number !== 1) {
    throw new Error("render: unsupported bundleVersion (expected 1)");
  }
  const manifest = readJson(bundleDir, "manifest.json") as unknown as BundleManifest;
  const theme = readJson(bundleDir, manifest.theme);
  const assetManifest = existsSync(join(bundleDir, "assets", "manifest.json"))
    ? (readJson(bundleDir, "assets", "manifest.json") as Record<string, { path: string }>)
    : {};
  const data: Record<string, unknown> = {};
  const dataDir = join(bundleDir, "data");
  if (existsSync(dataDir)) {
    for (const f of readdirSync(dataDir)) {
      if (f.endsWith(".json")) data[f.slice(0, -5)] = JSON.parse(readFileSync(join(dataDir, f), "utf8"));
    }
  }
  mkdirSync(outDir, { recursive: true });
  const written: string[] = [];
  for (const slug of manifest.pages) {
    const page = readJson(bundleDir, join("pages", `${slug}.json`)) as unknown as PageDoc;
    const html = renderPage(manifest, theme, page, data, assetManifest);
    const dest = join(outDir, `${slug}.html`);
    writeFileSync(dest, html);
    written.push(dest);
  }
  return written;
}
