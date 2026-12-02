// Tells the CMS where the public site lives (read at runtime, so the port can change without a rebuild).
export const dynamic = "force-dynamic";

export function GET() {
  return Response.json({ url: (process.env.PUBLIC_SITE_URL || "http://localhost:3000").replace(/\/+$/, "") });
}
