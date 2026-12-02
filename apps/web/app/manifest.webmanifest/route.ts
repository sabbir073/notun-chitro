import { site } from "@/lib/xml";

export async function GET() {
  const { s } = await site();
  const icon = s.favicon_key ? `/media/${s.favicon_key}` : "/logo.png";
  return Response.json({ name: s.site_name, short_name: s.site_name, description: s.tagline, lang: "bn", start_url: "/", display: "standalone", background_color: "#ffffff", theme_color: s.color_primary || "#0b4f27", icons: [{ src: icon, sizes: "any", type: "image/png" }] }, { headers: { "Content-Type": "application/manifest+json", "Cache-Control": "public, s-maxage=3600" } });
}
