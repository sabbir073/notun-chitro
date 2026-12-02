"use client";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { call, deviceSignals, logout, refreshReader, rememberRead, toggleSave, track, useReader, viewPayload } from "@/lib/reader";
import type { Card, SectionRef } from "@/lib/types";
import { imgUrl } from "@/lib/img";
import { relTime } from "@/lib/bn";

const href = (a: Card) => `/${a.section?.slug || "news"}/${a.id}/${a.slug}`;
const input = "w-full border border-rule rounded px-3 py-2.5 bg-surface";
const btn = "bg-brand text-white rounded px-5 py-2.5 font-semibold disabled:opacity-60";
const pill = "border border-rule rounded-full px-3 py-1.5 text-[13px] font-semibold hover:bg-paper whitespace-nowrap inline-flex items-center gap-1.5";

/** Header button: "লগইন" for guests, the reader's name once signed in. */
export function AccountButton({ className = "", compact = false }: { className?: string; compact?: boolean }) {
  const { reader } = useReader();
  const label = reader ? reader.name.split(" ")[0] : "লগইন";
  return (
    <Link href={reader ? "/account" : "/login"} className={className} aria-label={reader ? "আমার অ্যাকাউন্ট" : "লগইন"}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden><circle cx="12" cy="8" r="4" /><path d="M4 21c0-4.4 3.6-8 8-8s8 3.6 8 8" /></svg>
      {!compact && <span className="max-w-[90px] truncate">{label}</span>}
    </Link>
  );
}

declare global { interface Window { google?: any } }

function GoogleButton({ clientId, onDone, onError }: { clientId: string; onDone: () => void; onError: (m: string) => void }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const init = () => {
      if (!window.google || !ref.current) return;
      window.google.accounts.id.initialize({
        client_id: clientId,
        callback: async (r: { credential: string }) => { try { await call("/auth/google", { credential: r.credential }); onDone(); } catch (e: any) { onError(e.message); } },
      });
      window.google.accounts.id.renderButton(ref.current, { theme: "outline", size: "large", text: "continue_with", width: 320, locale: "bn" });
    };
    if (window.google) { init(); return; }
    const s = document.createElement("script");
    s.src = "https://accounts.google.com/gsi/client"; s.async = true; s.onload = init;
    document.head.appendChild(s);
  }, [clientId, onDone, onError]);
  return <div ref={ref} className="flex justify-center min-h-[44px]" />;
}

export function LoginForm({ googleClientId }: { googleClientId?: string }) {
  const { reader, ready } = useReader();
  const [mode, setMode] = useState<"login" | "register" | "forgot" | "reset">("login");
  const [name, setName] = useState(""), [email, setEmail] = useState(""), [password, setPassword] = useState("");
  const [token, setToken] = useState(""), [msg, setMsg] = useState(""), [err, setErr] = useState(""), [busy, setBusy] = useState(false);

  useEffect(() => {
    const t = new URLSearchParams(location.search).get("reset");
    if (t) { setToken(t); setMode("reset"); }
  }, []);
  const done = async () => { await refreshReader(); location.href = new URLSearchParams(location.search).get("next") || "/account"; };
  useEffect(() => { if (ready && reader && mode !== "reset") location.replace("/account"); }, [ready, reader, mode]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr(""); setMsg(""); setBusy(true);
    try {
      if (mode === "login") { await call("/auth/login", { email, password }); await done(); }
      else if (mode === "register") { await call("/auth/register", { name, email, password }); await done(); }
      else if (mode === "forgot") { await call("/auth/forgot", { email }); setMsg("এই ইমেইলে অ্যাকাউন্ট থাকলে পাসওয়ার্ড রিসেটের লিংক পাঠানো হয়েছে।"); }
      else { await call("/auth/reset", { token, password }); await done(); }
    } catch (e: any) { setErr(e.message); }
    setBusy(false);
  };
  const title = { login: "লগইন", register: "নতুন অ্যাকাউন্ট", forgot: "পাসওয়ার্ড ভুলে গেছেন?", reset: "নতুন পাসওয়ার্ড দিন" }[mode];
  return (
    <div className="max-w-[420px] mx-auto border border-rule rounded-lg p-6 md:p-8 bg-surface">
      <h1 className="h-serif font-bold text-[26px] text-brand dark:text-accent mb-1 text-center">{title}</h1>
      <p className="text-ink2 text-sm text-center mb-5">খবর সংরক্ষণ, নিজের পছন্দের খবর ও নিজের নামে মন্তব্য করতে লগইন করুন।</p>
      {(mode === "login" || mode === "register") && (
        <div className="grid grid-cols-2 mb-5 border border-rule rounded overflow-hidden text-sm font-semibold" role="tablist">
          <button role="tab" aria-selected={mode === "login"} onClick={() => setMode("login")} className={`py-2 ${mode === "login" ? "bg-brand text-white" : ""}`}>লগইন</button>
          <button role="tab" aria-selected={mode === "register"} onClick={() => setMode("register")} className={`py-2 ${mode === "register" ? "bg-brand text-white" : ""}`}>নিবন্ধন</button>
        </div>
      )}
      <form onSubmit={submit} className="flex flex-col gap-3">
        {mode === "register" && <label className="text-sm font-semibold">আপনার নাম<input className={input + " mt-1 font-normal"} value={name} onChange={(e) => setName(e.target.value)} required maxLength={60} autoComplete="name" /></label>}
        {mode !== "reset" && <label className="text-sm font-semibold">ইমেইল<input type="email" className={input + " mt-1 font-normal"} value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" /></label>}
        {mode !== "forgot" && (
          <label className="text-sm font-semibold">{mode === "reset" ? "নতুন পাসওয়ার্ড" : "পাসওয়ার্ড"}
            <input type="password" className={input + " mt-1 font-normal"} value={password} onChange={(e) => setPassword(e.target.value)} required minLength={mode === "login" ? 1 : 8} autoComplete={mode === "login" ? "current-password" : "new-password"} />
            {mode !== "login" && <span className="block text-[12px] font-normal text-ink3 mt-1">কমপক্ষে ৮ অক্ষর</span>}
          </label>
        )}
        {err && <p role="alert" className="text-breaking text-sm font-semibold">{err}</p>}
        {msg && <p role="status" className="text-accent text-sm font-semibold">{msg}</p>}
        <button className={btn} disabled={busy}>{busy ? "অপেক্ষা করুন…" : { login: "লগইন করুন", register: "অ্যাকাউন্ট খুলুন", forgot: "রিসেট লিংক পাঠান", reset: "পাসওয়ার্ড সংরক্ষণ" }[mode]}</button>
      </form>
      <div className="text-sm text-center mt-4">
        {mode === "login" && <button onClick={() => setMode("forgot")} className="text-accent font-semibold">পাসওয়ার্ড ভুলে গেছেন?</button>}
        {(mode === "forgot" || mode === "reset") && <button onClick={() => setMode("login")} className="text-accent font-semibold">‹ লগইনে ফিরুন</button>}
      </div>
      {googleClientId && (mode === "login" || mode === "register") && (
        <div className="mt-5 pt-5 border-t border-rule">
          <GoogleButton clientId={googleClientId} onDone={done} onError={setErr} />
        </div>
      )}
    </div>
  );
}

type Loc = { divisions: { id: number; name_bn: string }[]; districts: { id: number; division_id: number; name_bn: string }[]; upazilas: { id: number; district_id: number; name_bn: string }[] };

export function AccountPanel({ sections }: { sections: SectionRef[] }) {
  const { reader, ready, saved } = useReader();
  const [name, setName] = useState(""), [dis, setDis] = useState(0), [upa, setUpa] = useState(0), [ints, setInts] = useState<number[]>([]);
  const [loc, setLoc] = useState<Loc | null>(null);
  const [msg, setMsg] = useState(""), [err, setErr] = useState("");
  const [cur, setCur] = useState(""), [pw, setPw] = useState(""), [pmsg, setPmsg] = useState("");

  useEffect(() => { if (ready && !reader) location.replace("/login"); }, [ready, reader]);
  useEffect(() => {
    if (!reader) return;
    setName(reader.name); setDis(reader.district_id || 0); setUpa(reader.upazila_id || 0); setInts(reader.interests || []);
    fetch("/api/v1/public/locations").then((r) => r.json()).then(setLoc).catch(() => {});
  }, [reader]);
  if (!reader) return <p className="py-16 text-center text-ink3">লোড হচ্ছে…</p>;

  const save = async (e: React.FormEvent) => {
    e.preventDefault(); setMsg(""); setErr("");
    try {
      await call("/me", { name, district_id: dis || null, upazila_id: upa || null, interests: ints }, "PUT");
      if (dis && loc) { const d = loc.districts.find((x) => x.id === dis); try { localStorage.setItem("my-district", JSON.stringify({ div: d?.division_id, dis, upa })); } catch {} }
      await refreshReader(); setMsg("✓ সংরক্ষিত হয়েছে");
    } catch (e: any) { setErr(e.message); }
  };
  const changePw = async (e: React.FormEvent) => {
    e.preventDefault(); setPmsg("");
    try { await call("/me/password", { current: cur, password: pw }); setCur(""); setPw(""); setPmsg("✓ পাসওয়ার্ড বদলানো হয়েছে"); await refreshReader(); } catch (e: any) { setPmsg(e.message); }
  };
  const card = "border border-rule rounded-lg p-5 bg-surface";
  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_340px]">
      <form onSubmit={save} className={card + " flex flex-col gap-4"}>
        <h2 className="h-serif font-bold text-xl">প্রোফাইল</h2>
        <label className="text-sm font-semibold">নাম<input className={input + " mt-1 font-normal"} value={name} onChange={(e) => setName(e.target.value)} required maxLength={60} /></label>
        <div className="text-sm"><span className="font-semibold">ইমেইল:</span> {reader.email}</div>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="text-sm font-semibold">আমার জেলা
            <select className={input + " mt-1 font-normal"} value={dis} onChange={(e) => { setDis(+e.target.value); setUpa(0); }}>
              <option value={0}>বেছে নিন</option>
              {loc?.divisions.map((dv) => <optgroup key={dv.id} label={dv.name_bn}>{loc.districts.filter((d) => d.division_id === dv.id).map((d) => <option key={d.id} value={d.id}>{d.name_bn}</option>)}</optgroup>)}
            </select>
          </label>
          <label className="text-sm font-semibold">উপজেলা
            <select className={input + " mt-1 font-normal"} value={upa} onChange={(e) => setUpa(+e.target.value)}>
              <option value={0}>সব উপজেলা</option>
              {loc?.upazilas.filter((u) => u.district_id === dis).map((u) => <option key={u.id} value={u.id}>{u.name_bn}</option>)}
            </select>
          </label>
        </div>
        <fieldset>
          <legend className="text-sm font-semibold mb-2">পছন্দের বিষয় (“আপনার জন্য” পাতায় এগুলোর খবর আগে দেখাবে)</legend>
          <div className="flex flex-wrap gap-2">
            {sections.map((s) => {
              const on = ints.includes(s.id);
              return <button type="button" key={s.id} aria-pressed={on} onClick={() => setInts(on ? ints.filter((x) => x !== s.id) : [...ints, s.id])} className={`rounded-full px-3 py-1.5 text-sm font-semibold border ${on ? "bg-brand text-white border-brand" : "border-rule"}`}>{on ? "✓ " : ""}{s.name}</button>;
            })}
          </div>
        </fieldset>
        {err && <p role="alert" className="text-breaking text-sm font-semibold">{err}</p>}
        <div className="flex items-center gap-3"><button className={btn}>সংরক্ষণ করুন</button>{msg && <span role="status" className="text-accent text-sm font-semibold">{msg}</span>}</div>
      </form>
      <div className="flex flex-col gap-6">
        <div className={card}>
          <h2 className="h-serif font-bold text-xl mb-3">আমার তালিকা</h2>
          <ul className="flex flex-col gap-2 text-[15px] font-semibold">
            <li><Link href="/saved" className="hl">সংরক্ষিত খবর ({saved.length.toLocaleString("bn-BD")}) ›</Link></li>
            <li><Link href="/for-you" className="hl">আপনার জন্য ›</Link></li>
            <li><Link href="/my-district" className="hl">আমার জেলা ›</Link></li>
          </ul>
        </div>
        <form onSubmit={changePw} className={card + " flex flex-col gap-3"}>
          <h2 className="h-serif font-bold text-xl">পাসওয়ার্ড</h2>
          {reader.has_password && <input type="password" className={input} placeholder="বর্তমান পাসওয়ার্ড" aria-label="বর্তমান পাসওয়ার্ড" value={cur} onChange={(e) => setCur(e.target.value)} required autoComplete="current-password" />}
          <input type="password" className={input} placeholder="নতুন পাসওয়ার্ড (কমপক্ষে ৮ অক্ষর)" aria-label="নতুন পাসওয়ার্ড" value={pw} onChange={(e) => setPw(e.target.value)} required minLength={8} autoComplete="new-password" />
          <button className="border border-brand text-brand dark:text-accent dark:border-accent rounded px-4 py-2 font-semibold">পাসওয়ার্ড বদলান</button>
          {pmsg && <p role="status" className="text-sm font-semibold">{pmsg}</p>}
        </form>
        <button onClick={async () => { await logout(); location.href = "/"; }} className="border border-rule rounded px-4 py-2.5 font-semibold text-breaking">লগআউট</button>
      </div>
    </div>
  );
}

function CardGrid({ items }: { items: Card[] }) {
  return (
    <div className="grid grid-cols-2 md:grid-cols-4 gap-x-5 gap-y-7">
      {items.map((a) => (
        <article key={a.id} className="flex flex-col gap-2 min-w-0">
          <Link href={href(a)} aria-hidden tabIndex={-1}><span className="thumb" style={{ aspectRatio: "16/9" }}>{a.image && <img src={imgUrl(a.image, 400, 225)} alt="" loading="lazy" width={400} height={225} />}</span></Link>
          {a.section && <span className="text-[13px] font-bold text-breaking">{a.section.name}</span>}
          <h3 className="h-serif text-[17px] font-semibold leading-[1.45]"><Link href={href(a)} className="hl">{a.headline}</Link></h3>
          <time dateTime={a.published_at} data-rel className="text-[13px] text-ink3">{relTime(a.published_at)}</time>
        </article>
      ))}
    </div>
  );
}

export function SavedList() {
  const { ready, saved } = useReader();
  const [items, setItems] = useState<Card[] | null>(null);
  const key = saved.join(",");
  useEffect(() => {
    if (!ready) return;
    if (!saved.length) { setItems([]); return; }
    fetch(`/api/v1/public/cards?ids=${saved.slice(0, 100).join(",")}`).then((r) => r.json()).then(setItems).catch(() => setItems([]));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ready, key]);
  if (items === null) return <p className="py-16 text-center text-ink3">লোড হচ্ছে…</p>;
  if (!items.length) return <p className="py-16 text-center text-ink3">এখনো কোনো খবর সংরক্ষণ করেননি। যেকোনো খবরের “সংরক্ষণ” বোতামে চাপ দিন।</p>;
  return <CardGrid items={items} />;
}

export function ForYouList() {
  const { ready, reader } = useReader();
  const [d, setD] = useState<{ items: Card[]; personalised: boolean } | null>(null);
  useEffect(() => {
    if (!ready) return;
    const s = deviceSignals();
    fetch(`/api/v1/public/for-you?sections=${s.sections.join(",")}&district=${s.district}&read=${s.read.slice(0, 60).join(",")}`, { credentials: "same-origin" })
      .then((r) => r.json()).then(setD).catch(() => setD({ items: [], personalised: false }));
  }, [ready, reader]);
  if (!d) return <p className="py-16 text-center text-ink3">লোড হচ্ছে…</p>;
  return (
    <>
      {!d.personalised && (
        <p className="bg-g50 rounded-md px-4 py-3 text-sm mb-5">
          এখন সবার জন্য জনপ্রিয় খবর দেখাচ্ছে। {reader ? <Link href="/account" className="text-accent font-semibold">পছন্দের বিষয় বেছে নিন ›</Link> : <Link href="/login" className="text-accent font-semibold">লগইন করে পছন্দের বিষয় বেছে নিন ›</Link>}
        </p>
      )}
      {d.items.length ? <CardGrid items={d.items} /> : <p className="py-16 text-center text-ink3">এখন দেখানোর মতো নতুন খবর নেই।</p>}
    </>
  );
}

/** Counts a view, remembers the story for "আপনার জন্য", and reports a completed read at 75% scroll. */
export function ArticleBeacon({ id, sectionId }: { id: number; sectionId?: number }) {
  useEffect(() => {
    let read = false;
    const t = setTimeout(() => {
      fetch(`/api/v1/public/articles/${id}/view`, { method: "POST", keepalive: true, credentials: "same-origin", body: viewPayload() }).catch(() => {});
      rememberRead(id, sectionId);
    }, 1500);
    const on = () => {
      const el = document.getElementById("article-body");
      if (read || !el) return;
      const r = el.getBoundingClientRect();
      if (r.bottom - window.innerHeight < r.height * 0.25) { read = true; track("read", { a: id }); }
    };
    window.addEventListener("scroll", on, { passive: true });
    return () => { clearTimeout(t); window.removeEventListener("scroll", on); };
  }, [id, sectionId]);
  return null;
}

/** Counts views of pages that are not stories (home, sections, search). Mounted once in the layout. */
export function PageBeacon() {
  const last = useRef("");
  useEffect(() => {
    const send = () => {
      const p = location.pathname;
      if (p === last.current) return;
      last.current = p;
      if (/^\/[^/]+\/\d+\//.test(p)) return; // stories report through ArticleBeacon
      track("view", { p });
    };
    send();
    const t = setInterval(send, 1500); // client-side navigation has no event to hook
    return () => clearInterval(t);
  }, []);
  return null;
}

export function SaveButton({ id, offline }: { id: number; offline: boolean }) {
  const { saved } = useReader();
  const on = saved.includes(id);
  return (
    <button onClick={() => toggleSave(id, location.pathname, offline)} aria-pressed={on} className={pill + (on ? " bg-g50 text-accent border-accent" : "")}>
      <svg width="14" height="14" viewBox="0 0 24 24" fill={on ? "currentColor" : "none"} stroke="currentColor" strokeWidth="2" aria-hidden><path d="M6 3h12v18l-6-4-6 4z" /></svg>
      {on ? "সংরক্ষিত" : "সংরক্ষণ"}
    </button>
  );
}

function wrapText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number, maxLines: number) {
  const words = text.split(/\s+/), lines: string[] = [];
  let cur = "";
  for (const w of words) {
    const t = cur ? cur + " " + w : w;
    if (ctx.measureText(t).width > maxWidth && cur) { lines.push(cur); cur = w; } else cur = t;
  }
  if (cur) lines.push(cur);
  if (lines.length > maxLines) { lines.length = maxLines; lines[maxLines - 1] = lines[maxLines - 1].replace(/[\s।,]*$/, "") + "…"; }
  return lines;
}
const loadImg = (src: string) => new Promise<HTMLImageElement | null>((res) => { const i = new Image(); i.onload = () => res(i); i.onerror = () => res(null); i.src = src; });

/** Draws a square share card (photo, headline, logo, date) in the browser and downloads it as PNG. */
export function PhotocardButton({ headline, image, logo, site, date, brand }: { headline: string; image: string; logo: string; site: string; date: string; brand: string }) {
  const [busy, setBusy] = useState(false);
  const make = async () => {
    setBusy(true);
    try {
      const S = 1080, c = document.createElement("canvas");
      c.width = S; c.height = S;
      const g = c.getContext("2d")!;
      // Use the fonts chosen in CMS settings (CSS variables set in layout.tsx).
      const css = getComputedStyle(document.documentElement);
      const HEAD = css.getPropertyValue("--f-head").trim() || '"Noto Serif Bengali"', BODY = css.getPropertyValue("--f-body").trim() || '"Noto Serif Bengali"';
      await Promise.all([document.fonts.load(`700 58px ${HEAD}`, headline), document.fonts.load(`600 30px ${BODY}`, date)]);
      g.fillStyle = "#ffffff"; g.fillRect(0, 0, S, S);
      const [photo, lg] = await Promise.all([image ? loadImg(image) : null, loadImg(logo)]);
      const ph = 608;
      if (photo) g.drawImage(photo, 0, 0, S, ph); else { g.fillStyle = brand; g.fillRect(0, 0, S, ph); }
      g.fillStyle = brand; g.fillRect(0, ph, S, 12);
      g.fillStyle = "#15181e"; g.textBaseline = "top";
      let size = 58;
      g.font = `700 ${size}px ${HEAD}`;
      let lines = wrapText(g, headline, S - 120, 4);
      if (lines.length > 3) { size = 50; g.font = `700 ${size}px ${HEAD}`; lines = wrapText(g, headline, S - 120, 4); }
      lines.forEach((l, i) => g.fillText(l, 60, ph + 50 + i * size * 1.45));
      g.fillStyle = "#f6f7f9"; g.fillRect(0, S - 130, S, 130);
      if (lg) { const h = 78, w = (lg.width / lg.height) * h; g.drawImage(lg, 60, S - 104, w, h); }
      g.fillStyle = "#4a5262"; g.font = `600 28px ${BODY}`; g.textAlign = "right";
      g.fillText(date, S - 60, S - 100); g.fillText(site, S - 60, S - 58);
      const a = document.createElement("a");
      a.href = c.toDataURL("image/png"); a.download = "photocard.png"; a.click();
      track("share", { p: "ফটোকার্ড" });
    } catch {}
    setBusy(false);
  };
  return <button onClick={make} disabled={busy} className={pill}>{busy ? "তৈরি হচ্ছে…" : "ফটোকার্ড"}</button>;
}

/** "খবরটি শুনুন": asks the server for the audio (made once per story) and plays it. */
export function ListenButton({ id }: { id: number }) {
  const [state, setState] = useState<"idle" | "loading" | "ready" | "error">("idle");
  const [src, setSrc] = useState("");
  const load = async (tries = 0): Promise<void> => {
    setState("loading");
    try {
      const res = await fetch(`/api/v1/public/articles/${id}/audio`);
      const d = await res.json();
      if (res.status === 202 && tries < 20) { await new Promise((r) => setTimeout(r, 4000)); return load(tries + 1); }
      if (!res.ok || !d.key) throw new Error();
      setSrc(`/media/${d.key}`); setState("ready");
    } catch { setState("error"); }
  };
  if (state === "ready") return <audio src={src} controls autoPlay className="w-full my-4" aria-label="খবরটি শুনুন" />;
  return (
    <button onClick={() => load()} disabled={state === "loading"} className={pill}>
      <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor" aria-hidden><path d="M8 5v14l11-7z" /></svg>
      {state === "loading" ? "অডিও তৈরি হচ্ছে…" : state === "error" ? "অডিও পাওয়া যায়নি, আবার চেষ্টা করুন" : "খবরটি শুনুন"}
    </button>
  );
}

/** "খবরকে প্রশ্ন করুন": answers only from this story's text. */
export function AskBox({ id }: { id: number }) {
  const [q, setQ] = useState(""), [busy, setBusy] = useState(false), [err, setErr] = useState("");
  const [log, setLog] = useState<{ q: string; a: string }[]>([]);
  const ask = async (e: React.FormEvent) => {
    e.preventDefault();
    if (q.trim().length < 3) return;
    setBusy(true); setErr("");
    try { const d = await call(`/articles/${id}/ask`, { q }); setLog((l) => [...l, { q, a: d.answer }]); setQ(""); } catch (e: any) { setErr(e.message); }
    setBusy(false);
  };
  return (
    <section className="border border-rule rounded-md p-4 my-6 bg-g50" aria-label="খবরকে প্রশ্ন করুন">
      <h2 className="font-bold text-accent text-[15px] mb-1">✦ এই খবরকে প্রশ্ন করুন</h2>
      <p className="text-[13px] text-ink2 mb-3">এআই শুধু এই খবরের তথ্য থেকে উত্তর দেয়। উত্তর ভুল হতে পারে, মূল খবর মিলিয়ে নিন।</p>
      {log.map((x, i) => (
        <div key={i} className="mb-3 text-[15px]"><p className="font-semibold">প্রশ্ন: {x.q}</p><p className="mt-1">{x.a}</p></div>
      ))}
      <form onSubmit={ask} className="flex gap-2">
        <input className={input} value={q} onChange={(e) => setQ(e.target.value)} placeholder="যেমন: কতটি জেলায় শীতবস্ত্র দেওয়া হবে?" aria-label="আপনার প্রশ্ন" maxLength={300} />
        <button className={btn + " shrink-0"} disabled={busy}>{busy ? "…" : "জিজ্ঞাসা"}</button>
      </form>
      {err && <p role="alert" className="text-breaking text-sm font-semibold mt-2">{err}</p>}
    </section>
  );
}

function b64ToBytes(s: string) {
  const pad = "=".repeat((4 - (s.length % 4)) % 4);
  const raw = atob((s + pad).replace(/-/g, "+").replace(/_/g, "/"));
  return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

/** Registers the service worker (offline reading) and offers breaking-news notifications. */
export function AppShell({ offline, push, vapidKey }: { offline: boolean; push: boolean; vapidKey: string }) {
  const [ask, setAsk] = useState(false);
  useEffect(() => {
    if (!("serviceWorker" in navigator) || (!offline && !push)) return;
    navigator.serviceWorker.register("/sw.js").catch(() => {});
    if (!push || !vapidKey || !("PushManager" in window) || !("Notification" in window)) return;
    try {
      if (Notification.permission === "default" && localStorage.getItem("push-ask") !== "no") { const t = setTimeout(() => setAsk(true), 8000); return () => clearTimeout(t); }
      if (Notification.permission === "granted") subscribe(vapidKey);
    } catch {}
  }, [offline, push, vapidKey]);
  if (!ask) return null;
  const yes = async () => { setAsk(false); try { if ((await Notification.requestPermission()) === "granted") await subscribe(vapidKey); } catch {} };
  const no = () => { setAsk(false); try { localStorage.setItem("push-ask", "no"); } catch {} };
  return (
    <div role="dialog" aria-label="নোটিফিকেশন" className="fixed z-40 left-3 right-3 top-3 md:left-auto md:right-4 md:max-w-[380px] bg-surface border border-rule rounded-lg shadow-lg p-4 text-sm">
      <p className="font-semibold mb-3">ব্রেকিং খবর সবার আগে পেতে নোটিফিকেশন চালু করবেন?</p>
      <div className="flex gap-2 justify-end">
        <button onClick={no} className="border border-rule rounded px-4 py-2 font-semibold">এখন নয়</button>
        <button onClick={yes} className="bg-brand text-white rounded px-4 py-2 font-semibold">চালু করুন</button>
      </div>
    </div>
  );
}

async function subscribe(vapidKey: string) {
  const reg = await navigator.serviceWorker.ready;
  const sub = (await reg.pushManager.getSubscription()) || (await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: b64ToBytes(vapidKey) }));
  await call("/push/subscribe", sub.toJSON());
}
