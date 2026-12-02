import { api } from "@/lib/api";
import { site, xml } from "@/lib/xml";

// Sitemap index: one static sitemap for sections/pages + one per month of articles.
export async function GET() {
  const { base } = await site();
  const months = await api<{ month: string; lastmod: string }[]>("/sitemap/articles", { revalidate: 600 });
  const items = [`<sitemap><loc>${base}/sitemap/pages</loc></sitemap>`, ...months.map((m) => `<sitemap><loc>${base}/sitemap/${m.month}</loc><lastmod>${m.lastmod}</lastmod></sitemap>`)];
  return xml(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${items.join("")}</sitemapindex>`, 600);
}
