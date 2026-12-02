import { entries, esc, site, xml } from "@/lib/xml";

// Google News sitemap: articles from the last 48 hours.
export async function GET() {
  const { s, base } = await site();
  const rows = await entries("/sitemap/news");
  return xml(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:news="http://www.google.com/schemas/sitemap-news/0.9">${rows
    .map((e) => `<url><loc>${base}/${e.section}/${e.id}/${esc(e.slug)}</loc><news:news><news:publication><news:name>${esc(s.site_name)}</news:name><news:language>bn</news:language></news:publication><news:publication_date>${e.published_at}</news:publication_date><news:title>${esc(e.headline)}</news:title></news:news></url>`)
    .join("")}</urlset>`, 120);
}
