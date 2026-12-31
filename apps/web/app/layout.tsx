import type { Metadata, Viewport } from "next";
import { connection } from "next/server";
import "./globals.css";
import { getBootstrap } from "@/lib/api";
import { Footer, Header } from "@/components/Chrome";
import { CookieBanner, TabBar, TimeUpdater } from "@/components/Islands";
import { AppShell, PageBeacon } from "@/components/Reader";
import { mediaUrl, ogImage } from "@/lib/img";
import { AdSlot } from "@/components/AdSlot";

const FONTS: Record<string, string> = { hind: '"Hind Siliguri"', anek: '"Anek Bangla"', noto_sans: '"Noto Sans Bengali"', noto_serif: '"Noto Serif Bengali"' };

export async function generateMetadata(): Promise<Metadata> {
  await connection();
  const { settings: s } = await getBootstrap();
  return {
    metadataBase: new URL(s.site_url || "http://localhost:3000"),
    title: { default: `${s.site_name} | ${s.tagline}`, template: `%s | ${s.site_name}` },
    description: s.meta_description,
    applicationName: s.site_name,
    manifest: "/manifest.webmanifest",
    icons: s.favicon_key ? { icon: mediaUrl(s.favicon_key) } : { icon: [{ url: "/favicon.png", sizes: "32x32" }, { url: "/icon-192.png", sizes: "192x192" }], apple: "/apple-touch-icon.png" },
    openGraph: { siteName: s.site_name, locale: "bn_BD", type: "website", images: [ogImage(s)] },
    twitter: { card: "summary_large_image" },
    robots: { index: true, follow: true, "max-image-preview": "large" },
    verification: { google: s.google_site_verification || undefined, other: s.bing_site_verification ? { "msvalidate.01": s.bing_site_verification } : undefined },
    other: s.facebook_app_id_meta ? { "fb:app_id": s.facebook_app_id_meta } : undefined,
  };
}

export const viewport: Viewport = { width: "device-width", initialScale: 1, themeColor: "#0b4f27" };

// Runs before paint: applies saved theme and low-data mode without a flash.
const boot = (def: string) => `(function(){try{var d=document.documentElement,t=localStorage.getItem("theme")||"${def}";if(t==="system")t=matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light";d.dataset.theme=t;var c=navigator.connection;if(localStorage.getItem("low-data")==="1"||(c&&c.saveData))d.dataset.low="1";var f=localStorage.getItem("font-size");if(f)d.style.setProperty("--article-size",f+"px")}catch(e){}})()`;

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  // Render on request instead of at build time: the image must build without a running API,
  // and nothing is ever baked in. Speed comes from the tagged data cache (lib/api.ts) and the CDN.
  await connection();
  const b = await getBootstrap();
  const s = b.settings;
  const face = (v: string) => FONTS[v] || (v === "custom" && custom ? '"NC Custom"' : FONTS.noto_serif);
  const clean = (u: unknown) => (typeof u === "string" && /^(https:\/\/|\/)[^\s"'()\\<>]+$/.test(u) ? u : "");
  const cu = clean(s.font_custom_url), cb = clean(s.font_custom_bold_url) || cu;
  const custom = cu ? `@font-face{font-family:"NC Custom";src:url("${cu}");font-weight:100 500;font-display:swap}@font-face{font-family:"NC Custom";src:url("${cb}");font-weight:600 900;font-display:swap}` : "";
  const fonts = `${custom}:root{--f-body:${face(s.font_body)};--f-head:${face(s.font_heading)}}`;
  const vars = `:root{--brand:${s.color_primary};--breaking:${s.color_breaking};--article-size:${Number(s.article_font_size) || 18}px}:root:not([data-theme="dark"]){--accent:${s.color_accent}}`;
  return (
    <html lang="bn" suppressHydrationWarning>
      <head>
        <style dangerouslySetInnerHTML={{ __html: vars + fonts }} />
        <script dangerouslySetInnerHTML={{ __html: boot(s.dark_mode_default || "system") }} />
        <link rel="alternate" type="application/rss+xml" title={s.site_name} href="/rss.xml" />
      </head>
      <body>
        <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:bg-surface focus:p-3">মূল লেখায় যান</a>
        <Header b={b} />
        <AdSlot slot="header_leaderboard" ads={b.ads} enabled={!!s.ads_enabled} hideEmpty className="mt-3 px-3" />
        <main id="main">{children}</main>
        <Footer b={b} />
        {s.ads_enabled && (b.ads.mobile_sticky || []).some((a) => a.device !== "desktop") && (
          <div className="md:hidden fixed inset-x-0 z-30 bg-surface border-t border-rule py-1" style={{ bottom: "calc(52px + env(safe-area-inset-bottom))" }}>
            <AdSlot slot="mobile_sticky" ads={b.ads} enabled hideEmpty />
          </div>
        )}
        <TabBar items={b.menus.mobile_tabs || []} />
        <TimeUpdater />
        {s.cookie_banner && <CookieBanner text={s.cookie_text} />}
        <AppShell offline={!!s.f_offline} push={!!s.push_enabled} vapidKey={s.vapid_public_key || ""} />
        {s.first_party_stats && <PageBeacon />}
        {s.ga4_measurement_id && (
          <>
            <script async src={`https://www.googletagmanager.com/gtag/js?id=${s.ga4_measurement_id}`} />
            <script dangerouslySetInnerHTML={{ __html: `window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments)}gtag('js',new Date());gtag('config',${JSON.stringify(s.ga4_measurement_id)});` }} />
          </>
        )}
      </body>
    </html>
  );
}
