import { site } from "@/lib/xml";

export async function GET() {
  const { s } = await site();
  const icons = s.favicon_key
    ? [{ src: `/media/${s.favicon_key}`, sizes: "any" }]
    : [{ src: "/icon-192.png", sizes: "192x192", type: "image/png" }, { src: "/icon-512.png", sizes: "512x512", type: "image/png" }, { src: "/icon-maskable.png", sizes: "512x512", type: "image/png", purpose: "maskable" }];
  return Response.json({ name: s.site_name, short_name: s.site_name, description: s.tagline, lang: "bn", start_url: "/", display: "standalone", background_color: "#ffffff", theme_color: s.color_primary || "#0b4f27", icons }, { headers: { "Content-Type": "application/manifest+json", "Cache-Control": "public, s-maxage=3600" } });
}
