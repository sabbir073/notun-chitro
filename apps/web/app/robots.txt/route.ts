import { site, text } from "@/lib/xml";

export async function GET() {
  const { s, base } = await site();
  const lines = ["User-agent: *", "Allow: /", "Disallow: /search", "Disallow: /api/", "", `Sitemap: ${base}/sitemap.xml`, `Sitemap: ${base}/news-sitemap.xml`];
  if (s.robots_extra) lines.push("", String(s.robots_extra));
  return text(lines.join("\n") + "\n");
}
