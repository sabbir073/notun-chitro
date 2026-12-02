"use client";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { bnInt, get, thumb, when } from "@/lib/api";
import { Badge, Btn, Loading, PageHead, Table, useLoad } from "@/components/ui";
import { useMe } from "@/components/Shell";
import { STATUS } from "@/lib/status";



function List() {
  const sp = useSearchParams();
  const router = useRouter();
  const { can } = useMe();
  const [status, setStatus] = useState(sp.get("status") || "");
  const [q, setQ] = useState(""), [qd, setQd] = useState("");
  const [section, setSection] = useState(""), [type, setType] = useState(""), [mine, setMine] = useState(false);
  const [page, setPage] = useState(1);
  const [look] = useLoad(() => get("/lookups"));
  useEffect(() => { const t = setTimeout(() => { setQd(q); setPage(1); }, 300); return () => clearTimeout(t); }, [q]);
  const [d] = useLoad(() => get(`/articles?page=${page}&status=${status}&q=${encodeURIComponent(qd)}&section=${section}&type=${type}${mine ? "&mine=1" : ""}`), [page, status, qd, section, type, mine]);
  const tabs = [["", "সব"], ...Object.entries(STATUS).map(([k, v]) => [k, v.label])];
  return (
    <>
      <PageHead title="সব খবর">{can("article.create") && <Btn onClick={() => router.push("/articles/new")}>+ নতুন খবর</Btn>}</PageHead>
      <div className="flex flex-wrap gap-2 mb-3">
        {tabs.map(([k, l]) => <button key={k} onClick={() => { setStatus(k); setPage(1); }} className={`rounded-full px-4 py-1.5 text-sm font-semibold ${status === k ? "bg-brand text-white" : "bg-white border border-rule"}`}>{l}{k && d?.counts?.[k] ? ` (${bnInt(d.counts[k])})` : ""}</button>)}
      </div>
      <div className="flex flex-wrap gap-2 mb-4 items-center">
        <input className="inp !w-[260px]" placeholder="শিরোনাম খুঁজুন…" value={q} onChange={(e) => setQ(e.target.value)} />
        <select aria-label="বিভাগ" className="inp !w-[170px]" value={section} onChange={(e) => { setSection(e.target.value); setPage(1); }}><option value="">সব বিভাগ</option>{look?.sections.map((s: any) => <option key={s.id} value={s.id}>{s.parent_id ? "↳ " : ""}{s.name}</option>)}</select>
        <select aria-label="ধরন" className="inp !w-[140px]" value={type} onChange={(e) => { setType(e.target.value); setPage(1); }}><option value="">সব ধরন</option>{look?.article_types.map((t: any) => <option key={t.value} value={t.value}>{t.label}</option>)}</select>
        <label className="text-sm flex items-center gap-1.5"><input type="checkbox" checked={mine} onChange={(e) => { setMine(e.target.checked); setPage(1); }} />শুধু আমার</label>
      </div>
      {!d ? <Loading /> : (
        <Table rows={d.items} rowKey={(r: any) => r.id} cols={[
          { head: "", cell: (r: any) => (r.image ? <img src={thumb(r.image, 128, 80)} alt="" className="w-16 h-10 object-cover rounded" /> : <span className="block w-16 h-10 bg-bg rounded" />) },
          { head: "শিরোনাম", cell: (r: any) => <Link href={`/articles/${r.id}`} className="font-semibold hover:text-accent">{r.is_breaking && <span className="text-danger">● </span>}{r.headline}</Link> },
          { head: "বিভাগ", cell: (r: any) => r.section },
          { head: "লেখক", cell: (r: any) => r.author },
          { head: "অবস্থা", cell: (r: any) => <Badge tone={STATUS[r.status]?.tone}>{STATUS[r.status]?.label || r.status}</Badge> },
          { head: "ভিউ", cell: (r: any) => bnInt(r.views) },
          { head: "সময়", cell: (r: any) => <span className="whitespace-nowrap text-ink3">{when(r.status === "scheduled" ? r.scheduled_at : r.published_at || r.updated_at)}</span> },
        ]} />
      )}
      {d && d.total > d.per_page && (
        <div className="flex justify-center items-center gap-2 mt-4">
          <Btn kind="ghost" disabled={page <= 1} onClick={() => setPage(page - 1)}>‹ আগের</Btn>
          <span className="text-sm px-2">পাতা {bnInt(page)} / {bnInt(Math.ceil(d.total / d.per_page))} · মোট {bnInt(d.total)}</span>
          <Btn kind="ghost" disabled={page * d.per_page >= d.total} onClick={() => setPage(page + 1)}>পরের ›</Btn>
        </div>
      )}
    </>
  );
}

export default function Articles() {
  return <Suspense fallback={<Loading />}><List /></Suspense>;
}
