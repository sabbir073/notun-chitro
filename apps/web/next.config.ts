import type { NextConfig } from "next";

const API = process.env.API_INTERNAL_URL || "http://localhost:8080";
const IMG = process.env.IMGPROXY_INTERNAL_URL || "http://localhost:8081";
const STORAGE = process.env.STORAGE_INTERNAL_URL || "http://localhost:8333";

// Category addresses of the previous WordPress site, so shared links and search results keep working.
const OLD_CATEGORIES: Record<string, string> = {
  "জাতীয়": "national",
  "আন্তর্জাতিক": "international",
  "রাজনীতি": "politics",
  "সারাবাংলা": "country",
  "অর্থ-ও-বাণিজ্য": "economy",
  "আইন-আদালত": "law-courts",
  "রাজধানী": "national",
  "বিজ্ঞান-ও-প্রযুক্তি": "technology",
  "খেলাধুলা": "sports",
  "বিনোদন": "entertainment",
  "স্বাস্থ্য": "health",
  "লাইফস্টাইল": "lifestyle",
  "শিক্ষাঙ্গন": "education",
  "ধর্ম-ও-জীবন": "religion",
  "ফিচার-সাহিত্য": "feature",
  "বিচিত্র-খবর": "feature",
  "বিচিত্র-খবর/মতামত": "opinion",
  "সম্পাদকীয়": "opinion",
  "অপরাধ": "crime",
  "অন্যান্য": "latest",
  "অন্যান্য/প্রবাস": "probash",
  "কৃষি-ও-বানিজ্য": "agriculture",
  "জনতার-কথা": "opinion",
  "বিশেষ-প্রতিবেদন": "feature",
  "সাহিত্য-ও-সাংস্কৃতি": "literature",
  "স্লাইডার": "latest",
};

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  images: { unoptimized: true }, // images are resized by imgproxy (see lib/img.ts)
  async redirects() {
    return [
      // WordPress wrote "য়" as one character in some addresses and as two in others.
      ...Object.entries(OLD_CATEGORIES).flatMap(([from, to]) => [[from, to], [from.replaceAll("\u09af\u09bc", "\u09df"), to]]).filter(([f], i, l) => i === 0 || l[i - 1][0] !== f).flatMap(([from, to]) => ["", "/page/:n(\\d+)", "/feed"].map((tail) => ({ source: `/category/${encodeURI(from)}${tail}`, destination: `/${to}`, permanent: true }))),
      { source: `/${encodeURI("আমাদের-পরিবার")}`, destination: "/page/about", permanent: true },
      // WordPress short links: /?p=123
      { source: "/", has: [{ type: "query", key: "p", value: "(?<p>\\d+)" }], destination: "/old-story/:p", permanent: true },
      { source: "/feed", destination: "/rss.xml", permanent: true },
    ];
  },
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
