import { api } from "@/lib/api";
import type { Card } from "@/lib/types";
import { esc, site, xml } from "@/lib/xml";

export async function GET() {
  const { s, base } = await site();
  const d = await api<{ items: Card[] }>("/latest?per=50", { revalidate: 120 });
  const items = d.items.map((a) => {
    const link = `${base}/${a.section?.slug || "news"}/${a.id}/${esc(a.slug)}`;
    return `<item><title>${esc(a.headline)}</title><link>${link}</link><guid isPermaLink="false">${base}/a/${a.id}</guid><pubDate>${new Date(a.published_at).toUTCString()}</pubDate>${a.section ? `<category>${esc(a.section.name)}</category>` : ""}<description>${esc(a.summary || "")}</description>${a.image ? `<enclosure url="${base}/media/${esc(a.image.key)}" type="image/jpeg" length="0"/>` : ""}</item>`;
  });
  return xml(`<rss version="2.0"><channel><title>${esc(s.site_name)}</title><link>${base}</link><description>${esc(s.meta_description || s.tagline || "")}</description><language>bn</language>${items.join("")}</channel></rss>`, 120);
}
