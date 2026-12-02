"use client";
import { useEffect, useState } from "react";
import { bn, get, put } from "@/lib/api";
import { Badge, Btn, Field, Loading, PageHead, Toggle, useAction, useLoad } from "@/components/ui";
import { ArticlePicker } from "@/components/ArticlePicker";

type Block = { id: number; type: string; title: string; layout: string; config: Record<string, any>; sort: number; is_active: boolean };
type BT = { type: string; label: string; layouts?: string[]; fields?: string[]; slots?: string[] };
type Slot = { slot: string; article_id: number | null; headline: string; pinned: boolean };
const LAYOUT: Record<string, string> = { lead_6: "লিড + ৫", big_grid: "বড় গ্রিড", cards_4: "৪ কার্ড", lead_list: "লিড + তালিকা", lead_bullets: "লিড + বুলেট", thumb_list: "ছোট ছবির তালিকা", grid_2x2: "২×২ গ্রিড", bullets: "শুধু বুলেট", lead_thumbs: "লিড + ছোট ছবি" };

export default function Homepage() {
  const [d, reload] = useLoad(() => get("/homepage"));
  const [look] = useLoad(() => Promise.all([get("/lookups"), get("/polls")]).then(([l, polls]) => ({ ...l, polls })));
  const [blocks, setBlocks] = useState<Block[]>([]);
  const [slots, setSlots] = useState<Slot[]>([]);
  const [pick, setPick] = useState<string | null>(null);
  const [open, setOpen] = useState<number | null>(null);
  const [dirty, setDirty] = useState({ blocks: false, slots: false });
  const { run, busy } = useAction();

  useEffect(() => {
    if (!d) return;
    setBlocks(d.blocks);
    const lead: BT = d.block_types.find((b: BT) => b.type === "lead");
    setSlots((lead.slots || []).map((s) => d.slots.find((x: Slot) => x.slot === s) || { slot: s, article_id: null, headline: "", pinned: false }));
    setDirty({ blocks: false, slots: false });
  }, [d]);
  if (!d || !look) return <Loading />;

  const types: BT[] = d.block_types;
  const bt = (t: string) => types.find((x) => x.type === t);
  const upd = (i: number, p: Partial<Block>) => { setBlocks(blocks.map((b, j) => (j === i ? { ...b, ...p } : b))); setDirty((x) => ({ ...x, blocks: true })); };
  const cfg = (i: number, p: Record<string, any>) => upd(i, { config: { ...blocks[i].config, ...p } });
  const move = (i: number, dir: number) => { const c = [...blocks]; [c[i], c[i + dir]] = [c[i + dir], c[i]]; setBlocks(c); setDirty((x) => ({ ...x, blocks: true })); };
  const setSlot = (name: string, p: Partial<Slot>) => { setSlots(slots.map((s) => (s.slot === name ? { ...s, ...p } : s))); setDirty((x) => ({ ...x, slots: true })); };
  const secOpts = look.sections.map((s: any) => <option key={s.id} value={s.id}>{s.parent_id ? "↳ " : ""}{s.name}</option>);
  const leadAuto: any[] = d.preview?.blocks?.find((b: any) => b.type === "lead")?.articles || [];

  const save = () => run(async () => {
    if (dirty.slots) await put("/homepage/slots", slots.map((s) => ({ slot: s.slot, article_id: s.article_id, pinned: s.pinned })));
    if (dirty.blocks) await put("/homepage/blocks", blocks.map((b, i) => ({ ...b, sort: i })));
    reload();
  }, "প্রচ্ছদ সংরক্ষণ হয়েছে। সাইটে কয়েক সেকেন্ডে দেখা যাবে।");

  return (
    <>
      <PageHead title="প্রচ্ছদ সাজান" sub="ওপরের ছয়টি প্রধান খবর হাতে বসান, আর নিচের ব্লকগুলোর ক্রম, বিভাগ ও লেআউট ঠিক করুন।">
        <Btn onClick={save} disabled={busy || !(dirty.blocks || dirty.slots)}>{busy ? "সংরক্ষণ হচ্ছে…" : "প্রচ্ছদ সংরক্ষণ করুন"}</Btn>
      </PageHead>

      <div className="card p-4 mb-5">
        <div className="font-bold mb-1">প্রধান খবর (লিড এলাকা)</div>
        <p className="text-sm text-ink2 mb-3">ঘর খালি রাখলে সর্বশেষ খবর নিজে থেকে বসে। “পিন” করলে নতুন খবর এলেও এটি সরবে না।</p>
        <div className="grid md:grid-cols-2 gap-2">
          {slots.map((s, i) => (
            <div key={s.slot} className="border border-rule rounded-md p-3 flex items-center gap-3">
              <span className="w-8 h-8 rounded-full bg-brand text-white grid place-items-center font-bold shrink-0">{bn(i + 1)}</span>
              <div className="flex-1 min-w-0">
                {s.article_id ? <div className="font-semibold text-sm truncate">{s.headline}</div> : <div className="text-sm text-ink3 truncate">স্বয়ংক্রিয়: {leadAuto[i]?.headline || "সর্বশেষ খবর"}</div>}
                <div className="flex items-center gap-3 mt-1">
                  <button className="text-accent text-[13px] font-semibold" onClick={() => setPick(s.slot)}>{s.article_id ? "বদলান" : "খবর বসান"}</button>
                  {s.article_id && <button className="text-danger text-[13px] font-semibold" onClick={() => setSlot(s.slot, { article_id: null, headline: "", pinned: false })}>খালি করুন</button>}
                  {s.article_id && <label className="text-[13px] flex items-center gap-1"><input type="checkbox" checked={s.pinned} onChange={(e) => setSlot(s.slot, { pinned: e.target.checked })} />পিন</label>}
                </div>
              </div>
              {i === 0 && <Badge tone="red">প্রধান</Badge>}
            </div>
          ))}
        </div>
      </div>

      <div className="font-bold mb-2">প্রচ্ছদের ব্লক (ওপর থেকে নিচে)</div>
      <div className="flex flex-col gap-2">
        {blocks.map((b, i) => {
          const t = bt(b.type);
          const f = t?.fields || [];
          const cols: any[] = b.config.columns || [];
          return (
            <div key={b.id || `n${i}`} className={`card ${b.is_active ? "" : "opacity-60"}`}>
              <div className="flex flex-wrap items-center gap-3 px-4 py-2.5">
                <span className="flex flex-col leading-none text-ink3">
                  <button disabled={i === 0} onClick={() => move(i, -1)} aria-label="ওপরে">▲</button>
                  <button disabled={i === blocks.length - 1} onClick={() => move(i, 1)} aria-label="নিচে">▼</button>
                </span>
                <div className="flex-1 min-w-[180px]">
                  <b>{t?.label || b.type}</b>
                  <div className="text-xs text-ink3">{[b.title, b.config.section_id && look.sections.find((s: any) => s.id === b.config.section_id)?.name, cols.length ? cols.map((c) => look.sections.find((s: any) => s.id === c.section_id)?.name).filter(Boolean).join(" · ") : "", LAYOUT[b.layout]].filter(Boolean).join(" — ")}</div>
                </div>
                <Toggle checked={b.is_active} onChange={(v) => upd(i, { is_active: v })} />
                <Btn kind="soft" small onClick={() => setOpen(open === i ? null : i)}>{open === i ? "বন্ধ" : "সেটিং"}</Btn>
                {b.type !== "lead" && <button className="text-danger text-xl px-1" aria-label="ব্লক সরান" onClick={() => { setBlocks(blocks.filter((_, j) => j !== i)); setDirty((x) => ({ ...x, blocks: true })); setOpen(null); }}>×</button>}
              </div>
              {open === i && (
                <div className="border-t border-rule p-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-4 bg-bg rounded-b-[10px]">
                  <Field label="শিরোনাম (খালি রাখলে বিভাগের নাম)"><input className="inp" value={b.title} onChange={(e) => upd(i, { title: e.target.value })} /></Field>
                  {t?.layouts && t.layouts.length > 1 && <Field label="লেআউট"><select className="inp" value={b.layout} onChange={(e) => upd(i, { layout: e.target.value })}>{t.layouts.map((l) => <option key={l} value={l}>{LAYOUT[l] || l}</option>)}</select></Field>}
                  {f.includes("section_id") && <Field label="বিভাগ"><select className="inp" value={b.config.section_id ?? ""} onChange={(e) => cfg(i, { section_id: e.target.value ? Number(e.target.value) : null })}><option value="">(বাছুন)</option>{secOpts}</select></Field>}
                  {f.includes("count") && <Field label="কয়টি খবর"><input className="inp" type="number" min={1} max={20} value={b.config.count ?? 5} onChange={(e) => cfg(i, { count: Number(e.target.value) })} /></Field>}
                  {f.includes("slot") && <Field label="বিজ্ঞাপনের জায়গা"><select className="inp" value={b.config.slot || ""} onChange={(e) => cfg(i, { slot: e.target.value })}>{look.ad_slots.map((s: any) => <option key={s.key} value={s.key}>{s.label}</option>)}</select></Field>}
                  {f.includes("event_tag_id") && <Field label="ঘটনাপ্রবাহ"><select className="inp" value={b.config.event_tag_id ?? ""} onChange={(e) => cfg(i, { event_tag_id: e.target.value ? Number(e.target.value) : null })}><option value="">(সর্বশেষটি)</option>{look.events.filter((x: any) => x.kind === "event").map((x: any) => <option key={x.id} value={x.id}>{x.name}</option>)}</select></Field>}
                  {f.includes("poll_id") && <Field label="ভোট"><select className="inp" value={b.config.poll_id ?? ""} onChange={(e) => cfg(i, { poll_id: e.target.value ? Number(e.target.value) : null })}><option value="">(সর্বশেষ সক্রিয়)</option>{look.polls.map((x: any) => <option key={x.id} value={x.id}>{x.question}</option>)}</select></Field>}
                  {f.includes("html") && <Field label="HTML" className="sm:col-span-2 lg:col-span-4"><textarea className="inp min-h-[140px] font-mono text-[13px]" dir="ltr" value={b.config.html || ""} onChange={(e) => cfg(i, { html: e.target.value })} /></Field>}
                  {f.includes("columns") && (
                    <div className="sm:col-span-2 lg:col-span-4">
                      <div className="text-[13px] font-semibold text-ink2 mb-1">কলাম (পাশাপাশি বিভাগ, ২ থেকে ৪টি)</div>
                      {cols.map((c, k) => (
                        <div key={k} className="flex flex-wrap gap-2 mb-2 items-center">
                          <select className="inp !w-[200px]" value={c.section_id ?? ""} onChange={(e) => cfg(i, { columns: cols.map((x, j) => (j === k ? { ...x, section_id: Number(e.target.value) } : x)) })}><option value="">(বিভাগ)</option>{secOpts}</select>
                          <select className="inp !w-[190px]" value={c.layout || ""} onChange={(e) => cfg(i, { columns: cols.map((x, j) => (j === k ? { ...x, layout: e.target.value } : x)) })}>{t?.layouts?.map((l) => <option key={l} value={l}>{LAYOUT[l] || l}</option>)}</select>
                          <input className="inp !w-[90px]" type="number" min={1} max={12} value={c.count ?? 5} onChange={(e) => cfg(i, { columns: cols.map((x, j) => (j === k ? { ...x, count: Number(e.target.value) } : x)) })} />
                          <button className="text-danger text-xl px-1" aria-label="কলাম সরান" onClick={() => cfg(i, { columns: cols.filter((_, j) => j !== k) })}>×</button>
                        </div>
                      ))}
                      {cols.length < 4 && <Btn kind="ghost" small onClick={() => cfg(i, { columns: [...cols, { section_id: null, layout: t?.layouts?.[0] || "lead_list", count: 5 }] })}>+ কলাম</Btn>}
                    </div>
                  )}
                </div>
              )}
            </div>
          );
        })}
      </div>
      <div className="card p-4 mt-3 flex flex-wrap items-center gap-2">
        <b className="mr-2">নতুন ব্লক যোগ করুন:</b>
        {types.filter((t) => t.type !== "lead").map((t) => (
          <Btn key={t.type} kind="ghost" small onClick={() => { setBlocks([...blocks, { id: 0, type: t.type, title: "", layout: t.layouts?.[0] || "", config: t.fields?.includes("columns") ? { columns: [] } : t.fields?.includes("count") ? { count: 5 } : {}, sort: blocks.length, is_active: true }]); setDirty((x) => ({ ...x, blocks: true })); setOpen(blocks.length); }}>+ {t.label}</Btn>
        ))}
      </div>
      {pick && <ArticlePicker onClose={() => setPick(null)} onPick={(a) => { setSlot(pick, { article_id: a.id, headline: a.headline }); setPick(null); }} />}
    </>
  );
}
