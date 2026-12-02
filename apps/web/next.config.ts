import type { NextConfig } from "next";

const API = process.env.API_INTERNAL_URL || "http://localhost:8080";
const IMG = process.env.IMGPROXY_INTERNAL_URL || "http://localhost:8081";
const STORAGE = process.env.STORAGE_INTERNAL_URL || "http://localhost:8333";

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  images: { unoptimized: true }, // images are resized by imgproxy (see lib/img.ts)
  async rewrites() {
    return [
      { source: "/api/v1/public/:path*", destination: `${API}/api/v1/public/:path*` },
      { source: "/img/:path*", destination: `${IMG}/:path*` },
      { source: "/media/:path*", destination: `${STORAGE}/media/:path*` },
    ];
  },
  async headers() {
    const secure = [
      { key: "X-Content-Type-Options", value: "nosniff" },
      { key: "X-Frame-Options", value: "SAMEORIGIN" },
      { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
      { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=(self), payment=()" },
      { key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" },
    ];
    return [
      { source: "/:path*", headers: secure },
      // Pages are the same for every visitor (anything personal loads in the browser afterwards),
      // so the CDN may keep them for a minute and serve a stale copy while it refreshes.
      // The worker purges the CDN on publish, so readers still see new stories within seconds.
      { source: "/((?!api/|_next/|img/|media/|sw\\.js).*)", headers: [{ key: "Cache-Control", value: "public, max-age=0, s-maxage=60, stale-while-revalidate=600" }] },
      { source: "/sw.js", headers: [{ key: "Cache-Control", value: "no-cache" }] },
      { source: "/img/:path*", headers: [{ key: "Cache-Control", value: "public, max-age=31536000, immutable" }] },
      { source: "/media/:path*", headers: [{ key: "Cache-Control", value: "public, max-age=31536000, immutable" }] },
    ];
  },
};

export default nextConfig;
