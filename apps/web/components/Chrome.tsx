import Link from "next/link";
import { LowDataToggle } from "@/components/ArticleIslands";
import type { Bootstrap, MenuItem } from "@/lib/types";
import { dateLine } from "@/lib/bn";
import { mediaUrl } from "@/lib/img";
import { IconChevron, IconPin } from "./Icons";
import { MobileMenu, SearchButton, ThemeToggle } from "./Islands";
import { AccountButton } from "./Reader";

function Logo({ b, className = "", footer = false }: { b: Bootstrap; className?: string; footer?: boolean }) {
  const s = b.settings;
  const src = s.logo_key ? mediaUrl(s.logo_key) : "/logo.png";
  // A logo uploaded without a dark version is used in both themes.
  const dark = s.logo_dark_key ? mediaUrl(s.logo_dark_key) : s.logo_key ? src : "/logo-dark.png";
  const img = (url: string, theme = "") => <img src={url} alt={s.site_name} width={840} height={222} className={`h-auto ${className} ${theme}`} loading={theme.startsWith("hidden") ? "lazy" : undefined} fetchPriority={footer || theme.startsWith("hidden") ? undefined : "high"} />;
  if (footer) return <span className="inline-block bg-white rounded p-2">{img(src)}</span>;
  return dark === src ? img(src) : <>{img(src, "dark:hidden")}{img(dark, "hidden dark:inline-block")}</>;
}

function NavLink({ i, className }: { i: MenuItem; className: string }) {
  return <Link href={i.url || "#"} target={i.new_tab ? "_blank" : undefined} className={className}>{i.label}</Link>;
}

export function Header({ b }: { b: Bootstrap }) {
  const s = b.settings;
  const main = b.menus.main || [], more = b.menus.more || [], top = b.menus.top || [];
  const ticker = b.breaking.filter((x) => x.show_ticker);
  const banner = b.breaking.find((x) => x.show_banner);
  const weather = (b.widgets.weather?.rows || []).find((r) => r.label === s.default_weather_city) || b.widgets.weather?.rows?.[0];
  const maghrib = (b.widgets.prayer?.rows || []).find((r) => r.key === "maghrib");
  const today = dateLine(new Date(), { bangla: s.show_bangla_date, hijri: s.show_hijri_date, hijriAdjust: Number(s.hijri_adjust_days) || 0 });

  return (
    <header>
      {/* Top bar */}
      <div className="bg-paper border-b border-rule text-[13px] text-ink2">
        <div className="wrap flex items-center justify-between h-[35px] gap-4">
          <span className="truncate" suppressHydrationWarning>{today}</span>
          <div className="hidden md:flex items-center gap-6">
            {top.map((i) => (
              <Link key={i.id} href={i.url} className={`hl flex items-center gap-1.5 ${i.highlight ? "font-bold text-ink" : ""}`}>
                {i.highlight && <span className="live-dot" />}{i.label}
              </Link>
            ))}
            <ThemeToggle />
          </div>
          <ThemeToggle className="md:hidden" />
        </div>
      </div>

      {/* Masthead */}
      <div className="wrap hidden md:grid grid-cols-[300px_1fr_300px] items-center py-[22px]">
        <div className="text-sm">
          {weather && (
            <>
              <div className="font-semibold flex items-center gap-2"><span className="text-breaking">☀</span>{weather.label} {String(weather.value).replace(" · ", " · ")}</div>
              {maghrib && <div className="text-[13px] text-ink3">মাগরিব {maghrib.value}</div>}
            </>
          )}
        </div>
        <Link href="/" className="justify-self-center" aria-label={`${s.site_name} প্রথম পাতা`}><Logo b={b} className="w-[420px]" /></Link>
        <div className="flex justify-end gap-2.5">
          {s.f_my_district && (
            <Link href="/my-district" className="flex items-center gap-1.5 border border-brand text-brand dark:text-accent dark:border-accent rounded-full px-4 py-2 text-sm font-semibold"><IconPin width={16} height={16} />আমার জেলা</Link>
          )}
          {s.reader_login_enabled && (
            <AccountButton className="flex items-center gap-1.5 bg-brand text-white rounded-full px-4 py-2 text-sm font-semibold" />
          )}
        </div>
      </div>

      {/* Mobile masthead */}
      <div className="md:hidden wrap flex items-center justify-between py-2">
        <MobileMenu main={main} more={more} top={top} />
        <Link href="/" aria-label={`${s.site_name} প্রথম পাতা`}><Logo b={b} className="w-[170px]" /></Link>
        <div className="flex items-center">
          {s.reader_login_enabled && <AccountButton compact className="p-2 text-ink" />}
          <Link href="/search" aria-label="খুঁজুন" className="p-2 text-ink"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg></Link>
        </div>
      </div>

      {/* Main nav (sticky) */}
      <nav className="bg-brand text-white sticky top-0 z-30" aria-label="প্রধান মেনু">
        <div className="wrap flex items-center h-[45px] md:h-[49px]">
          <ul className="flex items-center overflow-x-auto no-scrollbar -mx-3 md:mx-0 md:-ml-4 flex-1 whitespace-nowrap">
            {main.map((i) => (
              <li key={i.id}><NavLink i={i} className="block px-3 md:px-4 py-3 text-[15px] md:text-base font-semibold hover:bg-white/10" /></li>
            ))}
            {more.length > 0 && (
              <li className="group hidden md:block static">
                <button className="flex items-center gap-1 px-4 py-3 text-base font-semibold hover:bg-white/10" aria-haspopup="true">আরও <IconChevron /></button>
                {/* Mega menu: groups and links come from CMS → মেনু → "আরও" */}
                <div className="invisible opacity-0 group-hover:visible group-hover:opacity-100 group-focus-within:visible group-focus-within:opacity-100 transition-opacity absolute left-0 right-0 top-full bg-surface text-ink shadow-xl border-t-2 border-accent">
                  <div className="wrap grid gap-8 py-7" style={{ gridTemplateColumns: `repeat(${Math.min(more.length, 6)}, minmax(0,1fr))` }}>
                    {more.map((g) => (
                      <div key={g.id}>
                        <div className="text-[13px] font-bold text-breaking border-b border-rule pb-2 mb-2">{g.url ? <Link href={g.url}>{g.label}</Link> : g.label}</div>
                        <ul>
                          {g.children.map((c) => (
                            <li key={c.id}><NavLink i={c} className="block py-1.5 font-semibold hl" /></li>
                          ))}
                        </ul>
                      </div>
                    ))}
                  </div>
                </div>
              </li>
            )}
          </ul>
          <div className="hidden md:block"><SearchButton /></div>
        </div>
      </nav>

      {banner && (
        <div className="bg-breaking text-white">
          <div className="wrap py-2.5 font-semibold h-serif text-lg flex gap-3 items-center">
            <span className="bg-white text-breaking text-xs font-bold px-2 py-0.5 rounded shrink-0">ব্রেকিং</span>
            {banner.url ? <Link href={banner.url}>{banner.text}</Link> : banner.text}
          </div>
        </div>
      )}

      {/* Breaking ticker */}
      {ticker.length > 0 && (
        <div className="border-b border-rule">
          <div className="wrap flex items-center gap-4 h-[46px] md:h-[53px]">
            <span className="bg-breaking text-white text-[13px] font-bold rounded px-2.5 py-1 flex items-center gap-1.5 shrink-0"><span className="w-1.5 h-1.5 rounded-full bg-white" />ব্রেকিং</span>
            <div className="ticker overflow-hidden flex-1">
              <div className="ticker-track font-semibold text-[15px]">
                {[0, 1].map((k) => (
                  <span key={k} aria-hidden={k === 1} className="inline-flex">
                    {ticker.map((t) => (
                      <span key={t.id} className="inline-flex items-center">
                        {t.url ? <Link href={t.url} className="hl">{t.text}</Link> : <span>{t.text}</span>}
                        <span className="mx-5 text-ink3">•</span>
                      </span>
                    ))}
                  </span>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Trending */}
      {s.show_trending_bar && b.trending.length > 0 && (
        <div className="border-b border-rule">
          <div className="wrap flex items-center gap-2.5 h-[48px] md:h-[52px] overflow-x-auto no-scrollbar whitespace-nowrap">
            <span className="text-sm font-bold text-brand dark:text-accent">ট্রেন্ডিং</span>
            {b.trending.map((t) => (
              <Link key={t.id} href={`/topic/${t.slug}`} className="bg-g50 text-brand dark:text-accent text-[13px] font-semibold rounded-full px-3.5 py-1">{t.name}</Link>
            ))}
          </div>
        </div>
      )}
    </header>
  );
}

export function Footer({ b }: { b: Bootstrap }) {
  const s = b.settings;
  const col = (title: string, items: MenuItem[] = []) => (
    <div>
      <div className="font-bold mb-3">{title}</div>
      <ul className="flex flex-col gap-2 text-[15px] text-white/85">
        {items.map((i) => <li key={i.id}><Link href={i.url} className="hover:text-white">{i.label}</Link></li>)}
      </ul>
    </div>
  );
  const social = [["ফেসবুক", s.facebook_url], ["ইউটিউব", s.youtube_url], ["এক্স", s.x_url], ["ইনস্টাগ্রাম", s.instagram_url], ["টিকটক", s.tiktok_url]].filter((x) => x[1]);
  return (
    <footer className="bg-brand text-white mt-12 pb-16 md:pb-0">
      <div className="wrap grid gap-8 py-10 grid-cols-2 md:grid-cols-[1.6fr_1fr_1fr_1fr_1.6fr]">
        <div className="col-span-2 md:col-span-1">
          <Link href="/"><Logo b={b} footer className="w-[230px]" /></Link>
          <p className="mt-4 text-[15px] text-white/85 max-w-[320px]">{s.footer_about}</p>
          {social.length > 0 && (
            <div className="mt-4 flex flex-wrap gap-x-3 gap-y-1 text-sm font-semibold">
              {social.map(([n, u]) => <a key={n} href={u} target="_blank" rel="noopener">{n}</a>)}
            </div>
          )}
        </div>
        {col("বিভাগ", b.menus.footer_sections)}
        {col("আরও", b.menus.footer_more)}
        {col("সেবা", b.menus.footer_services)}
        <div className="col-span-2 md:col-span-1">
          <div className="font-bold mb-3">সম্পাদকীয় কার্যালয়</div>
          <ul className="flex flex-col gap-2 text-[15px] text-white/85">
            <li>{s.editor_line}</li>
            <li>বার্তা ও বাণিজ্যিক কার্যালয়: {s.office_address}</li>
            {s.phone && <li>ফোন: {s.phone}</li>}
            {s.email && <li>ইমেইল: <a href={`mailto:${s.email}`}>{s.email}</a></li>}
            {s.ads_email && <li>বিজ্ঞাপন: <a href={`mailto:${s.ads_email}`}>{s.ads_email}</a></li>}
          </ul>
        </div>
      </div>
      <div className="border-t border-white/15">
        <div className="wrap flex flex-wrap items-center justify-between gap-3 py-4 text-[13px] text-white/80">
          <span suppressHydrationWarning>© {new Intl.NumberFormat("bn-BD", { useGrouping: false }).format(new Date().getFullYear())} {s.copyright}</span>
          <ul className="flex flex-wrap gap-x-5 gap-y-1">
            {(b.menus.footer_bottom || []).map((i) => <li key={i.id}><Link href={i.url} className="hover:text-white">{i.label}</Link></li>)}
            {s.f_low_data && <li><LowDataToggle /></li>}
          </ul>
        </div>
      </div>
    </footer>
  );
}
