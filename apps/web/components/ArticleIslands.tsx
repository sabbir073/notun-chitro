"use client";
import { useEffect, useState } from "react";
import { bnNum, relTime } from "@/lib/bn";
import { track, useReader } from "@/lib/reader";

/** Counts a view after the cached page is shown (never blocks rendering). */
export function ViewBeacon({ id }: { id: number }) {
  useEffect(() => {
    const t = setTimeout(() => { fetch(`/api/v1/public/articles/${id}/view`, { method: "POST", keepalive: true }).catch(() => {}); }, 1500);
    return () => clearTimeout(t);
  }, [id]);
  return null;
}

export function ReadingProgress() {
  const [p, setP] = useState(0);
  useEffect(() => {
    const el = document.getElementById("article-body");
    const on = () => {
      if (!el) return;
      const r = el.getBoundingClientRect();
      setP(Math.max(0, Math.min(1, (window.innerHeight - r.top) / (r.height + window.innerHeight * 0.4))));
    };
    on();
    window.addEventListener("scroll", on, { passive: true });
    return () => window.removeEventListener("scroll", on);
  }, []);
  return <div className="fixed top-0 left-0 h-[3px] bg-breaking z-50" style={{ width: `${p * 100}%` }} aria-hidden />;
}

export function FontSize() {
  const set = (d: number) => {
    const root = document.documentElement;
    const cur = parseInt(getComputedStyle(root).getPropertyValue("--article-size")) || 18;
    const next = Math.max(15, Math.min(26, cur + d));
    root.style.setProperty("--article-size", next + "px");
    try { localStorage.setItem("font-size", String(next)); } catch {}
  };
  return (
    <span className="inline-flex border border-rule rounded-full overflow-hidden text-sm font-semibold">
      <button onClick={() => set(-1)} className="px-3 py-1.5 hover:bg-paper" aria-label="লেখা ছোট করুন">অ−</button>
      <button onClick={() => set(1)} className="px-3 py-1.5 hover:bg-paper border-l border-rule" aria-label="লেখা বড় করুন">অ+</button>
    </span>
  );
}

const enc = encodeURIComponent;

export function ShareBar({ title, compact = false }: { title: string; compact?: boolean }) {
  const [url, setUrl] = useState("");
  const [copied, setCopied] = useState(false);
  useEffect(() => setUrl(window.location.href.split("#")[0]), []);
  const items: [string, string][] = [
    ["ফেসবুক", `https://www.facebook.com/sharer/sharer.php?u=${enc(url)}`],
    ["হোয়াটসঅ্যাপ", `https://wa.me/?text=${enc(title + " " + url)}`],
    ["মেসেঞ্জার", `fb-messenger://share/?link=${enc(url)}`],
    ["এক্স", `https://twitter.com/intent/tweet?text=${enc(title)}&url=${enc(url)}`],
    ["টেলিগ্রাম", `https://t.me/share/url?url=${enc(url)}&text=${enc(title)}`],
    ["লিংকডইন", `https://www.linkedin.com/sharing/share-offsite/?url=${enc(url)}`],
    ["ইমেইল", `mailto:?subject=${enc(title)}&body=${enc(url)}`],
  ];
  const copy = async () => { try { await navigator.clipboard.writeText(url); track("share", { p: "লিংক কপি" }); setCopied(true); setTimeout(() => setCopied(false), 2000); } catch {} };
  const cls = "border border-rule rounded-full px-3 py-1.5 text-[13px] font-semibold hover:bg-paper whitespace-nowrap";
  return (
    <div className="flex flex-wrap items-center gap-2">
      {!compact && <span className="text-sm font-bold mr-1">শেয়ার করুন</span>}
      {(compact ? items.slice(0, 3) : items).map(([n, h]) => <a key={n} href={h} target="_blank" rel="noopener nofollow" className={cls} onClick={() => track("share", { p: n })}>{n}</a>)}
      <button onClick={copy} className={cls}>{copied ? "✓ কপি হয়েছে" : "লিংক কপি"}</button>
    </div>
  );
}

type Comment = { id: number; name: string; body: string; created_at: string };

export function Comments({ id, enabled, count, mode }: { id: number; enabled: boolean; count: number; mode: string }) {
  const [list, setList] = useState<Comment[] | null>(null);
  const [name, setName] = useState(""), [body, setBody] = useState(""), [msg, setMsg] = useState(""), [busy, setBusy] = useState(false);
  const { reader } = useReader();
  useEffect(() => { if (reader) setName(reader.name); }, [reader]);
  useEffect(() => {
    fetch(`/api/v1/public/articles/${id}/comments`).then((r) => r.json()).then(setList).catch(() => setList([]));
    try { setName(localStorage.getItem("comment-name") || ""); } catch {}
  }, [id]);
  const submit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setBusy(true); setMsg("");
    const website = (e.currentTarget.elements.namedItem("website") as HTMLInputElement)?.value || "";
    const r = await fetch(`/api/v1/public/articles/${id}/comments`, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name, body, website }) });
    const d = await r.json().catch(() => ({}));
    setBusy(false);
    if (!r.ok) { setMsg(d.error || "মন্তব্য পাঠানো যায়নি"); return; }
    try { localStorage.setItem("comment-name", name); } catch {}
    setBody("");
    setMsg(d.status === "approved" ? "✓ আপনার মন্তব্য প্রকাশিত হয়েছে" : "✓ ধন্যবাদ। মডারেটরের অনুমোদনের পর মন্তব্যটি দেখা যাবে।");
    if (d.status === "approved") fetch(`/api/v1/public/articles/${id}/comments`).then((x) => x.json()).then(setList);
  };
  return (
    <section id="comments" className="mt-10">
      <div className="flex items-end justify-between border-b-2 border-brand pb-2 mb-4">
        <h2 className="h-serif font-bold text-[22px] text-brand dark:text-accent">মন্তব্য ({bnNum(list?.length ?? count)})</h2>
      </div>
      {enabled ? (
        <form onSubmit={submit} className="border border-rule rounded-md p-4 flex flex-col gap-3">
          <input value={name} onChange={(e) => setName(e.target.value)} readOnly={!!reader} required maxLength={60} placeholder="আপনার নাম" className="border border-rule rounded px-3 py-2 bg-surface read-only:bg-paper" aria-label="আপনার নাম" />
          <textarea value={body} onChange={(e) => setBody(e.target.value)} required minLength={2} maxLength={2000} rows={3} placeholder="আপনার মন্তব্য লিখুন…" className="border border-rule rounded px-3 py-2 bg-surface" aria-label="মন্তব্য" />
          <input name="website" tabIndex={-1} autoComplete="off" className="hidden" aria-hidden />
          <div className="flex items-center gap-3 flex-wrap">
            <button disabled={busy} className="bg-brand text-white rounded px-5 py-2 text-sm font-semibold disabled:opacity-60">{busy ? "পাঠানো হচ্ছে…" : "মন্তব্য করুন"}</button>
            <span className="text-[13px] text-ink3" role="status">{msg || (mode === "pre" ? "মন্তব্য মডারেটরের অনুমোদনের পর প্রকাশিত হয়।" : "")}</span>
          </div>
        </form>
      ) : <p className="text-ink3 text-sm">এই খবরে মন্তব্য বন্ধ আছে।</p>}
      <ul className="mt-5 flex flex-col">
        {list?.map((c) => (
          <li key={c.id} className="flex gap-3 py-4 border-b border-rule">
            <span className="w-9 h-9 rounded-full bg-g100 shrink-0 flex items-center justify-center font-bold text-brand">{c.name.slice(0, 1)}</span>
            <div>
              <div className="font-bold text-sm">{c.name}</div>
              <p className="text-[15px] whitespace-pre-line">{c.body}</p>
              <time className="text-[13px] text-ink3" dateTime={c.created_at}>{relTime(c.created_at)}</time>
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}

type Live = { id: number; title: string; body_html: string; is_pinned: boolean; is_key: boolean; created_at: string };

/** Live blog: server-rendered first, then refreshed every 30s. */
export function LiveUpdates({ id, initial }: { id: number; initial: Live[] }) {
  const [list, setList] = useState(initial);
  useEffect(() => {
    const t = setInterval(() => { fetch(`/api/v1/public/articles/${id}/live`).then((r) => r.json()).then(setList).catch(() => {}); }, 30000);
    return () => clearInterval(t);
  }, [id]);
  if (!list.length) return null;
  return (
    <section className="mt-8">
      <h2 className="h-serif font-bold text-[22px] flex items-center gap-2 mb-4"><span className="live-dot" />লাইভ আপডেট</h2>
      <ol className="border-l-2 border-rule ml-1.5">
        {list.map((u) => (
          <li key={u.id} className={`relative pl-6 pb-6 ${u.is_pinned ? "bg-r50 py-3 pr-3 rounded-r" : ""}`}>
            <span className={`absolute -left-[7px] top-2 w-3 h-3 rounded-full ${u.is_key || u.is_pinned ? "bg-breaking" : "bg-accent"}`} />
            <time className="text-[13px] font-bold text-breaking" dateTime={u.created_at}>{relTime(u.created_at)}</time>
            {u.title && <h3 className="h-serif font-bold text-xl leading-snug mt-1">{u.title}</h3>}
            <div className="prose-bn mt-1" dangerouslySetInnerHTML={{ __html: u.body_html }} />
          </li>
        ))}
      </ol>
    </section>
  );
}

export function LowDataToggle() {
  const [on, setOn] = useState(false);
  useEffect(() => setOn(document.documentElement.dataset.low === "1"), []);
  const toggle = () => {
    const next = !on;
    if (next) document.documentElement.dataset.low = "1"; else delete document.documentElement.dataset.low;
    try { localStorage.setItem("low-data", next ? "1" : "0"); } catch {}
    setOn(next);
  };
  return <button onClick={toggle} className="text-[13px] underline">{on ? "লো-ডেটা মোড বন্ধ করুন" : "লো-ডেটা মোড চালু করুন"}</button>;
}
