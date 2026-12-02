import type { NextConfig } from "next";

const API = process.env.API_INTERNAL_URL || "http://localhost:8080";
const IMG = process.env.IMGPROXY_INTERNAL_URL || "http://localhost:8081";
const STORAGE = process.env.STORAGE_INTERNAL_URL || "http://localhost:8333";

// The CMS talks to the Go API through same-origin rewrites, so the session cookie stays first-party.
const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  async rewrites() {
    return [
      { source: "/api/v1/:path*", destination: `${API}/api/v1/:path*` },
      { source: "/img/:path*", destination: `${IMG}/:path*` },
      { source: "/media/:path*", destination: `${STORAGE}/media/:path*` },
    ];
  },
  async headers() {
    return [{ source: "/:path*", headers: [{ key: "X-Frame-Options", value: "DENY" }, { key: "X-Robots-Tag", value: "noindex, nofollow" }, { key: "Referrer-Policy", value: "same-origin" }, { key: "X-Content-Type-Options", value: "nosniff" }, { key: "Content-Security-Policy", value: "frame-ancestors 'none'" }, { key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" }] }];
  },
};

export default nextConfig;
