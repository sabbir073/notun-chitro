import { notFound } from "next/navigation";
import { entries, esc, site, xml } from "@/lib/xml";

export async function GET(_: Request, { params }: { params: Promise<{ month: string }> }) {
  const { month } = await params;
  const { b, base } = await site();
  if (month === "pages") {
    const urls = ["/", "/latest", "/video", "/photo", "/opinion", ...b.sections.map((s) => `/${s.slug}`)];
    return xml(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${urls.map((u) => `<url><loc>${base}${u}</loc><changefreq>hourly</changefreq></url>`).join("")}</urlset>`, 3600);
  }
  if (!/^\d{4}-\d{2}$/.test(month)) notFound();
  const rows = await entries(`/sitemap/articles?month=${month}`);
  return xml(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">${rows
    .map((e) => `<url><loc>${base}/${e.section}/${e.id}/${esc(e.slug)}</loc><lastmod>${e.updated_at}</lastmod>${e.image ? `<image:image><image:loc>${base}/media/${esc(e.image)}</image:loc></image:image>` : ""}</url>`)
    .join("")}</urlset>`, 600);
}
