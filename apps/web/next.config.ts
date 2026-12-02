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
    return [
      { source: "/img/:path*", headers: [{ key: "Cache-Control", value: "public, max-age=31536000, immutable" }] },
      { source: "/media/:path*", headers: [{ key: "Cache-Control", value: "public, max-age=31536000, immutable" }] },
    ];
  },
};

export default nextConfig;
