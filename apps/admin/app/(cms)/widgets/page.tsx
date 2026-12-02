"use client";
import { useState } from "react";
import { get, post, put, when } from "@/lib/api";
import { Badge, Btn, Loading, Modal, PageHead, Toggle, useAction, useLoad } from "@/components/ui";

type Row = { label: string; value: string; live?: boolean; change?: string };
const SRC: Record<string, string> = { manual: "হাতে লেখা", calculated: "স্বয়ংক্রিয় হিসাব", api: "API থেকে", demo: "ডেমো" };

export default function Widgets() {
  const [d, reload] = useLoad(() => get("/widgets"));
  const [edit, setEdit] = useState<{ key: string; label: string; data: any } | null>(null);
  const { run, busy } = useAction();
  if (!d) return <Loading />;
  const set = (patch: any) => setEdit((e) => e && { ...e, data: { ...e.data, ...patch } });
  const rows: Row[] = edit?.data.rows || [];
  const setRow = (i: number, patch: Partial<Row>) => set({ rows: rows.map((r, j) => (j === i ? { ...r, ...patch } : r)) });
  const isBrief = edit?.key === "daily_brief";
  return (
    <>
      <PageHead title="উইজেট ডেটা" sub="স্বর্ণের দাম, লাইভ স্কোর, শেয়ারবাজার, রাশিফল, ডেইলি ব্রিফ হাতে হালনাগাদ করুন। নামাজ ও আবহাওয়া নিজে থেকে আসে (শহর বদলাতে: সেটিংস → উইজেট)।" />
      <div className="grid md:grid-cols-2 gap-3">
        {d.keys.map((k: any) => {
          const v = d.values[k.key];
          return (
            <div key={k.key} className="card p-4">
              <div className="flex items-start justify-between gap-3">
                <div><b>{k.label}</b><div className="text-xs text-ink3 mt-0.5">{v ? <>{SRC[v.source] || v.source} · {when(v.fetched_at)}</> : "এখনো ডেটা নেই"}</div></div>
                <Btn kind="soft" small onClick={() => setEdit({ key: k.key, label: k.label, data: structuredClone(v?.data || JSON.parse(k.hint || "{}")) })}>সম্পাদনা</Btn>
              </div>
              {v?.data?.rows && <div className="mt-2 text-sm text-ink2">{v.data.rows.slice(0, 5).map((r: Row, i: number) => <span key={i} className="inline-block mr-3">{r.label}: <b className="text-ink">{r.value}</b></span>)}</div>}
              {v?.data?.items && <ul className="mt-2 text-sm text-ink2 list-disc pl-5">{v.data.items.slice(0, 3).map((t: string, i: number) => <li key={i}>{t}</li>)}</ul>}
              {v?.source === "demo" && <div className="mt-2"><Badge tone="amber">ডেমো মান, আসল ডেটা এলে বদলে যাবে</Badge></div>}
            </div>
          );
        })}
      </div>
      {edit && (
        <Modal title={edit.label} onClose={() => setEdit(null)} footer={<><Btn kind="ghost" onClick={() => setEdit(null)}>বাতিল</Btn><Btn disabled={busy} onClick={() => run(() => put(`/widgets/${edit.key}`, edit.data), "উইজেট হালনাগাদ হয়েছে").then(() => { setEdit(null); reload(); })}>সংরক্ষণ করুন</Btn></>}>
          <div className="grid grid-cols-2 gap-3 mb-4">
            {["title", "unit", "note", "edition", "city"].filter((k) => k in edit.data || (k === "title" && !isBrief) || (k === "note")).map((k) => (
              <label key={k} className="text-[13px] font-semibold text-ink2 flex flex-col gap-1">{({ title: "শিরোনাম", unit: "একক", note: "নোট", edition: "সংস্করণ", city: "শহর" } as any)[k]}<input className="inp" value={edit.data[k] || ""} onChange={(e) => set({ [k]: e.target.value })} /></label>
            ))}
          </div>
          {isBrief ? (
            <>
              <label className="text-[13px] font-semibold text-ink2 flex flex-col gap-1">ব্রিফের পয়েন্ট (প্রতি লাইনে একটি)
                <textarea className="inp min-h-[160px]" value={(edit.data.items || []).join("\n")} onChange={(e) => set({ items: e.target.value.split("\n") })} />
              </label>
              <div className="mt-3 flex flex-wrap items-center gap-3">
                <Btn kind="soft" small disabled={busy} onClick={async () => { const r = await run(() => post("/ai/brief"), "এআই খসড়া তৈরি হয়েছে। পড়ে ঠিক করে অনুমোদন দিন।"); if (r) set(r); }}>✦ এআই দিয়ে আজকের খসড়া তৈরি করুন</Btn>
                <span className="text-xs text-ink3">গত ১৮ ঘণ্টার শীর্ষ খবর থেকে। অনুমোদন না দিলে সাইটে যায় না।</span>
              </div>
              <div className="mt-3"><Toggle checked={!!edit.data.approved} onChange={(v) => set({ approved: v })} label="সম্পাদক অনুমোদিত (সাইটে দেখান)" /></div>
            </>
          ) : (
            <>
              <div className="text-[13px] font-semibold text-ink2 mb-1">সারি</div>
              {rows.map((r, i) => (
                <div key={i} className="flex gap-2 mb-2 items-center">
                  <input className="inp" placeholder="লেবেল" value={r.label} onChange={(e) => setRow(i, { label: e.target.value })} />
                  <input className="inp" placeholder="মান" value={r.value} onChange={(e) => setRow(i, { value: e.target.value })} />
                  {edit.key === "scores" && <label className="text-xs whitespace-nowrap flex items-center gap-1"><input type="checkbox" checked={!!r.live} onChange={(e) => setRow(i, { live: e.target.checked })} />লাইভ</label>}
                  <button className="text-danger text-xl px-1" aria-label="সরান" onClick={() => set({ rows: rows.filter((_, j) => j !== i) })}>×</button>
                </div>
              ))}
              <Btn kind="ghost" small onClick={() => set({ rows: [...rows, { label: "", value: "" }] })}>+ সারি যোগ করুন</Btn>
            </>
          )}
        </Modal>
      )}
    </>
  );
}
