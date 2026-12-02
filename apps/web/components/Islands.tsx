"use client";
import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import type { Card, MenuItem, Poll } from "@/lib/types";
import { bnNum, relTime } from "@/lib/bn";
import { imgUrl } from "@/lib/img";
import { IconClose, IconMenu, IconMoon, IconSearch, IconSun, ICONS } from "./Icons";

const href = (a: Card) => `/${a.section?.slug || "news"}/${a.id}/${a.slug}`;

/** Keeps every <time data-rel> fresh on cached pages. Mounted once in the layout. */
export function TimeUpdater() {
  useEffect(() => {
    const run = () => document.querySelectorAll<HTMLTimeElement>("time[data-rel]").forEach((t) => { t.textContent = relTime(t.dateTime); });
    run();
    const id = setInterval(run, 60000);
    return () => clearInterval(id);
  }, []);
  return null;
}

export function ThemeToggle({ className = "" }: { className?: string }) {
  const [dark, setDark] = useState(false);
  useEffect(() => setDark(document.documentElement.dataset.theme === "dark"), []);
  const toggle = () => {
    const next = dark ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try { localStorage.setItem("theme", next); } catch {}
    setDark(!dark);
  };
  return (
    <button onClick={toggle} aria-label={dark ? "লাইট মোড" : "ডার্ক মোড"} className={`p-1 ${className}`}>
      {dark ? <IconSun width={16} height={16} /> : <IconMoon width={16} height={16} />}
    </button>
  );
}

export function SearchButton() {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => { if (open) ref.current?.focus(); }, [open]);
  return (
    <>
      <button aria-label="খুঁজুন" onClick={() => setOpen(true)} className="p-2 text-white"><IconSearch width={20} height={20} /></button>
      {open && (
        <div className="fixed inset-0 z-50 bg-black/50" onClick={() => setOpen(false)}>
          <form action="/search" className="bg-surface p-4 md:p-6 shadow-lg" onClick={(e) => e.stopPropagation()} role="search">
            <div className="wrap flex gap-2">
              <input ref={ref} name="q" type="search" required minLength={2} placeholder="খবর খুঁজুন…" className="flex-1 border border-rule rounded px-4 py-3 text-lg bg-surface text-ink" />
              <button className="bg-brand text-white px-6 rounded font-semibold">খুঁজুন</button>
              <button type="button" aria-label="বন্ধ করুন" onClick={() => setOpen(false)} className="px-2 text-ink"><IconClose /></button>
            </div>
          </form>
        </div>
      )}
    </>
  );
}

export function MobileMenu({ main, more, top }: { main: MenuItem[]; more: MenuItem[]; top: MenuItem[] }) {
  const [open, setOpen] = useState(false);
  useEffect(() => {
    const h = () => setOpen(true);
    window.addEventListener("open-menu", h);
    return () => window.removeEventListener("open-menu", h);
  }, []);
  useEffect(() => { document.body.style.overflow = open ? "hidden" : ""; }, [open]);
  return (
    <>
      <button aria-label="মেনু" onClick={() => setOpen(true)} className="p-2 text-ink"><IconMenu width={24} height={24} /></button>
      {open && (
        <div className="fixed inset-0 z-50 bg-black/50" onClick={() => setOpen(false)}>
          <nav className="absolute inset-y-0 left-0 w-[86%] max-w-[360px] bg-surface overflow-y-auto p-5" onClick={(e) => e.stopPropagation()} aria-label="মেনু">
            <div className="flex justify-between items-center mb-4">
              <span className="h-serif font-bold text-xl text-brand dark:text-accent">সব বিভাগ</span>
              <button aria-label="বন্ধ করুন" onClick={() => setOpen(false)}><IconClose /></button>
            </div>
            <form action="/search" className="mb-4" role="search">
              <input name="q" type="search" placeholder="খবর খুঁজুন…" className="w-full border border-rule rounded px-3 py-2.5 bg-surface" />
            </form>
            <ul className="grid grid-cols-2 gap-x-4">
              {main.map((i) => (
                <li key={i.id}><Link href={i.url} onClick={() => setOpen(false)} className="block py-2.5 border-b border-rule font-semibold">{i.label}</Link></li>
              ))}
            </ul>
            {more.map((g) => (
              <div key={g.id} className="mt-5">
                <div className="text-[13px] font-bold text-breaking mb-1">{g.label}</div>
                <ul className="grid grid-cols-2 gap-x-4">
                  {g.children.map((c) => (
                    <li key={c.id}><Link href={c.url} onClick={() => setOpen(false)} className="block py-2 border-b border-rule">{c.label}</Link></li>
                  ))}
                </ul>
              </div>
            ))}
            <ul className="mt-5 flex flex-wrap gap-x-4 gap-y-2 text-sm text-ink2">
              {top.map((i) => <li key={i.id}><Link href={i.url} onClick={() => setOpen(false)}>{i.label}</Link></li>)}
            </ul>
          </nav>
        </div>
      )}
    </>
  );
}

export function TabBar({ items }: { items: MenuItem[] }) {
  return (
    <nav className="md:hidden fixed bottom-0 inset-x-0 z-40 bg-surface border-t border-rule grid" style={{ gridTemplateColumns: `repeat(${items.length || 1}, 1fr)`, paddingBottom: "env(safe-area-inset-bottom)" }} aria-label="দ্রুত মেনু">
      {items.map((i) => {
        const Icon = ICONS[i.icon || ""] || ICONS.home;
        const inner = (<><Icon width={20} height={20} /><span className="text-[11px] font-semibold">{i.label}</span></>);
        const cls = "flex flex-col items-center gap-0.5 py-2 text-ink2";
        return i.url === "#menu" ? (
          <button key={i.id} className={cls} onClick={() => window.dispatchEvent(new Event("open-menu"))}>{inner}</button>
        ) : (
          <Link key={i.id} href={i.url} className={cls}>{inner}</Link>
        );
      })}
    </nav>
  );
}

/** সর্বশেষ / সর্বাধিক পঠিত tabs in the lead area. */
export function LatestTabs({ latest, popular }: { latest: Card[]; popular: Card[] }) {
  const [tab, setTab] = useState<"l" | "p">("l");
  const list = tab === "l" ? latest : popular;
  return (
    <div>
      <div role="tablist" className="grid grid-cols-2 text-sm font-semibold">
        <button role="tab" aria-selected={tab === "l"} onClick={() => setTab("l")} className={`py-2 ${tab === "l" ? "bg-brand text-white" : "bg-g50 text-accent"}`}>সর্বশেষ</button>
        <button role="tab" aria-selected={tab === "p"} onClick={() => setTab("p")} className={`py-2 ${tab === "p" ? "bg-brand text-white" : "bg-g50 text-accent"}`}>সর্বাধিক পঠিত</button>
      </div>
      <ul>
        {list.slice(0, 8).map((a, i) => (
          <li key={a.id} className="py-3 border-b border-rule flex gap-3">
            {tab === "p" && <span className="h-serif font-bold text-2xl text-g100 leading-none pt-1">{bnNum(i + 1)}</span>}
            <div>
              <h3 className="h-serif text-base font-semibold leading-[1.45]"><Link href={href(a)} className="hl">{a.headline}</Link></h3>
              <time dateTime={a.published_at} data-rel className="text-[13px] text-ink3" suppressHydrationWarning>{relTime(a.published_at)}</time>
            </div>
          </li>
        ))}
      </ul>
      <Link href={tab === "l" ? "/latest" : "/popular"} className="mt-3 block text-center border border-brand text-brand dark:text-accent dark:border-accent rounded py-2 text-sm font-semibold">সব খবর দেখুন ›</Link>
    </div>
  );
}

type Loc = { divisions: { id: number; name_bn: string; slug: string }[]; districts: { id: number; division_id: number; name_bn: string; slug: string }[]; upazilas: { id: number; district_id: number; name_bn: string }[] };

/** আমার জেলা: personal, so it loads after the cached page (never part of the shared HTML). */
export function MyDistrict() {
  const [loc, setLoc] = useState<Loc | null>(null);
  const [div, setDiv] = useState(0), [dis, setDis] = useState(0), [upa, setUpa] = useState(0);
  const [items, setItems] = useState<Card[] | null>(null);
  const [scope, setScope] = useState("");
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    fetch("/api/v1/public/locations").then((r) => r.json()).then((l: Loc) => {
      setLoc(l);
      try {
        const s = JSON.parse(localStorage.getItem("my-district") || "null");
        if (s?.dis) { setDiv(s.div); setDis(s.dis); setUpa(s.upa || 0); setSaved(true); return; }
      } catch {}
      const dhaka = l.districts.find((d) => d.slug === "dhaka") || l.districts[0];
      if (dhaka) { setDiv(dhaka.division_id); setDis(dhaka.id); }
    }).catch(() => {});
  }, []);
  useEffect(() => {
    if (!dis) return;
    setItems(null);
    fetch(`/api/v1/public/district-feed?district=${dis}&upazila=${upa}`).then((r) => r.json()).then((d) => { setItems(d.items || []); setScope(d.scope || ""); }).catch(() => setItems([]));
  }, [dis, upa]);

  const save = () => { try { localStorage.setItem("my-district", JSON.stringify({ div, dis, upa })); } catch {} setSaved(true); };
  const district = loc?.districts.find((d) => d.id === dis);
  const sel = "border border-rule rounded px-3 py-2 bg-surface text-sm font-semibold min-w-[150px]";
  return (
    <div>
      <div className="flex items-end justify-between border-b-2 border-brand pb-2 mb-5">
        <h2 className="h-serif font-bold text-[22px] md:text-2xl text-brand dark:text-accent">আমার জেলা</h2>
        {district && <Link href={`/district/${district.slug}`} className="text-sm font-semibold text-breaking">{district.name_bn}র সব খবর ›</Link>}
      </div>
      <div className="flex flex-wrap items-center gap-3 mb-5">
        <span className="text-sm font-semibold">আপনার এলাকা:</span>
        <select aria-label="বিভাগ" className={sel} value={div} onChange={(e) => { const v = +e.target.value; setDiv(v); const first = loc?.districts.find((d) => d.division_id === v); setDis(first?.id || 0); setUpa(0); setSaved(false); }}>
          {loc?.divisions.map((d) => <option key={d.id} value={d.id}>{d.name_bn}</option>)}
        </select>
        <select aria-label="জেলা" className={sel} value={dis} onChange={(e) => { setDis(+e.target.value); setUpa(0); setSaved(false); }}>
          {loc?.districts.filter((d) => d.division_id === div).map((d) => <option key={d.id} value={d.id}>{d.name_bn}</option>)}
        </select>
        <select aria-label="উপজেলা" className={sel} value={upa} onChange={(e) => { setUpa(+e.target.value); setSaved(false); }}>
          <option value={0}>সব উপজেলা</option>
          {loc?.upazilas.filter((u) => u.district_id === dis).map((u) => <option key={u.id} value={u.id}>{u.name_bn}</option>)}
        </select>
        <button onClick={save} className="bg-brand text-white rounded px-4 py-2 text-sm font-semibold">{saved ? "✓ সংরক্ষিত" : "জেলা সংরক্ষণ করুন"}</button>
      </div>
      {items && items.length > 0 && district && scope !== "district" && scope !== "upazila" && (
        <p className="text-sm text-ink2 bg-g50 rounded px-3 py-2 mb-4">{district.name_bn} জেলার নতুন খবর এখনো নেই। {scope === "division" ? "একই বিভাগের" : "সারাদেশের"} খবর দেখানো হচ্ছে।</p>
      )}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-x-5 gap-y-6 min-h-[220px]">
        {items === null && [0, 1, 2, 3].map((i) => <div key={i} className="thumb" style={{ aspectRatio: "16/9" }} />)}
        {items?.length === 0 && <p className="col-span-full text-ink3 py-8 text-center">এই এলাকার কোনো খবর এখনো নেই।</p>}
        {items?.slice(0, 4).map((a) => (
          <article key={a.id} className="flex flex-col gap-2 min-w-0">
            <Link href={href(a)} aria-hidden tabIndex={-1}><span className="thumb" style={{ aspectRatio: "16/9" }}>{a.image && <img src={imgUrl(a.image, 400, 225)} alt="" loading="lazy" width={400} height={225} />}</span></Link>
            <h3 className="h-serif text-[17px] font-semibold leading-[1.45]"><Link href={href(a)} className="hl">{a.headline}</Link></h3>
            <time dateTime={a.published_at} data-rel className="text-[13px] text-ink3">{relTime(a.published_at)}</time>
          </article>
        ))}
      </div>
    </div>
  );
}

export function PollBox({ poll: initial }: { poll: Poll }) {
  const [poll, setPoll] = useState(initial);
  const [choice, setChoice] = useState(0);
  const [msg, setMsg] = useState("");
  const [voted, setVoted] = useState(false);
  useEffect(() => { try { setVoted(!!localStorage.getItem(`poll-${initial.id}`)); } catch {} }, [initial.id]);
  useEffect(() => { fetch(`/api/v1/public/polls/${initial.id}`).then((r) => r.ok ? r.json() : null).then((p) => p && setPoll(p)).catch(() => {}); }, [initial.id]);
  const vote = async () => {
    if (!choice) { setMsg("একটি উত্তর বেছে নিন"); return; }
    const r = await fetch(`/api/v1/public/polls/${poll.id}/vote`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ option_id: choice }) });
    const d = await r.json();
    if (r.ok) { setPoll(d); setMsg("ধন্যবাদ, আপনার ভোট গৃহীত হয়েছে"); } else setMsg(d.error || "ভোট দেওয়া যায়নি");
    try { localStorage.setItem(`poll-${poll.id}`, "1"); } catch {}
    setVoted(true);
  };
  const total = poll.total || 0;
  return (
    <div>
      <div className="text-[13px] font-bold text-breaking mb-2">অনলাইন ভোট</div>
      <h3 className="h-serif text-[19px] font-semibold leading-[1.4] mb-3">{poll.question}</h3>
      <div className="flex flex-col gap-3">
        {poll.options.map((o) => {
          const pct = total ? Math.round((o.votes * 100) / total) : 0;
          return (
            <label key={o.id} className="block cursor-pointer">
              <span className="flex justify-between text-sm font-semibold mb-1">
                <span className="flex items-center gap-2">{!voted && <input type="radio" name={`poll-${poll.id}`} checked={choice === o.id} onChange={() => setChoice(o.id)} className="accent-[var(--accent)]" />}{o.label}</span>
                <span className="text-accent">{bnNum(pct)}%</span>
              </span>
              <span className="block h-2 rounded-full bg-g50 overflow-hidden"><span className="block h-full rounded-full bg-accent" style={{ width: `${pct}%` }} /></span>
            </label>
          );
        })}
      </div>
      <div className="flex items-center gap-3 mt-4 flex-wrap">
        {!voted && <button onClick={vote} className="bg-brand text-white rounded px-4 py-2 text-sm font-semibold">ভোট দিন</button>}
        <span className="text-[13px] text-ink3" role="status">{msg || `মোট ভোট ${bnNum(total.toLocaleString("en-IN"))}`}</span>
      </div>
    </div>
  );
}

/** Cookie notice: text and on/off come from CMS settings. Shown once per browser. */
export function CookieBanner({ text }: { text: string }) {
  const [show, setShow] = useState(false);
  useEffect(() => { try { setShow(localStorage.getItem("cookie-ok") !== "1"); } catch {} }, []);
  if (!show) return null;
  return (
    <div role="region" aria-label="কুকি" className="fixed z-40 left-3 right-3 bottom-[72px] lg:bottom-4 lg:left-auto lg:right-4 lg:max-w-[420px] bg-surface border border-rule rounded-lg shadow-lg p-4 flex items-center gap-3 text-sm">
      <p className="flex-1">{text} <Link href="/page/privacy" className="text-breaking font-semibold">বিস্তারিত</Link></p>
      <button onClick={() => { try { localStorage.setItem("cookie-ok", "1"); } catch {} setShow(false); }} className="bg-brand text-white rounded px-4 py-2 font-semibold shrink-0">ঠিক আছে</button>
    </div>
  );
}
