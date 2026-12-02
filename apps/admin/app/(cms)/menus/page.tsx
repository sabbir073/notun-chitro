"use client";
import { useState } from "react";
import { bnInt, get, put } from "@/lib/api";
import { Btn, confirmAsk, Loading, PageHead, Toggle, useAction, useLoad } from "@/components/ui";

type Item = { id: number; label: string; url: string; section_id: number | null; icon: string; highlight: boolean; new_tab: boolean; is_active: boolean; children: Item[] };
const blank = (): Item => ({ id: 0, label: "", url: "", section_id: null, icon: "", highlight: false, new_tab: false, is_active: true, children: [] });
const NOTE: Record<string, string> = {
  main: "হেডারের সবুজ প্রধান মেনু। কোনো আইটেমের ভেতরে উপ-আইটেম দিলে সেটি মেগা মেনু (ড্রপডাউন) হয়ে খুলবে।",
  more: "“আরও” ড্রপডাউনের মেগা মেনু। প্রতিটি মূল আইটেম একটি কলামের শিরোনাম, উপ-আইটেম তার নিচের লিংক।",
  top: "সবার ওপরের সরু সারি (লাইভ টিভি, ভিডিও, আর্কাইভ…)।",
  mobile_tabs: "মোবাইলের নিচের ট্যাব বার। আইকন: home, clock, pin, play, menu, search, user।",
};

function Row({ it, sections, onChange, onRemove, onMove, depth, canUp, canDown }: { it: Item; sections: any[]; onChange: (i: Item) => void; onRemove: () => void; onMove: (d: number) => void; depth: number; canUp: boolean; canDown: boolean }) {
  const [open, setOpen] = useState(false);
  const set = (p: Partial<Item>) => onChange({ ...it, ...p });
  const kids = it.children || [];
  const setKid = (i: number, k: Item) => set({ children: kids.map((x, j) => (j === i ? k : x)) });
  const moveKid = (i: number, d: number) => { const c = [...kids]; [c[i], c[i + d]] = [c[i + d], c[i]]; set({ children: c }); };
  return (
    <div className={depth ? "ml-7 border-l-2 border-g50 pl-3" : ""}>
      <div className={`flex flex-wrap items-center gap-2 py-1.5 ${it.is_active ? "" : "opacity-50"}`}>
        <span className="flex flex-col leading-none text-ink3">
          <button disabled={!canUp} onClick={() => onMove(-1)} aria-label="ওপরে" className="hover:text-ink">▲</button>
          <button disabled={!canDown} onClick={() => onMove(1)} aria-label="নিচে" className="hover:text-ink">▼</button>
        </span>
        <input className="inp !w-[180px]" placeholder="লেখা" aria-label="লেখা" value={it.label} onChange={(e) => set({ label: e.target.value })} />
        <select aria-label="বিভাগ বা কাস্টম লিংক" className="inp !w-[170px]" value={it.section_id ?? ""} onChange={(e) => { const id = e.target.value ? Number(e.target.value) : null; const s = sections.find((x) => x.id === id); set({ section_id: id, url: s ? `/${s.slug}` : it.url, label: it.label || s?.name || "" }); }}>
          <option value="">কাস্টম লিংক</option>
          {sections.map((s) => <option key={s.id} value={s.id}>{s.parent_id ? "↳ " : ""}{s.name}</option>)}
        </select>
        <input className="inp !w-[190px] font-mono text-[13px]" placeholder="/latest বা https://…" aria-label="লিংক" value={it.url} disabled={!!it.section_id} onChange={(e) => set({ url: e.target.value })} />
        <button className="text-sm font-semibold text-accent" onClick={() => setOpen(!open)}>{open ? "কম" : "আরও"}</button>
        {depth === 0 && <Btn kind="ghost" small onClick={() => set({ children: [...kids, blank()] })}>+ উপ-আইটেম</Btn>}
        <button className="text-danger text-xl px-1 ml-auto" onClick={onRemove} aria-label="সরান">×</button>
      </div>
      {open && (
        <div className="flex flex-wrap items-center gap-5 pl-7 pb-2">
          <input className="inp !w-[130px]" placeholder="আইকন (ঐচ্ছিক)" value={it.icon} onChange={(e) => set({ icon: e.target.value })} />
          <Toggle checked={it.highlight} onChange={(v) => set({ highlight: v })} label="হাইলাইট (লাল)" />
          <Toggle checked={it.new_tab} onChange={(v) => set({ new_tab: v })} label="নতুন ট্যাবে" />
          <Toggle checked={it.is_active} onChange={(v) => set({ is_active: v })} label="সক্রিয়" />
        </div>
      )}
      {kids.map((k, i) => <Row key={i} it={k} sections={sections} depth={depth + 1} onChange={(x) => setKid(i, x)} onRemove={() => set({ children: kids.filter((_, j) => j !== i) })} onMove={(d) => moveKid(i, d)} canUp={i > 0} canDown={i < kids.length - 1} />)}
    </div>
  );
}

export default function Menus() {
  const [menus, reloadMenus] = useLoad(() => get<any[]>("/menus"));
  const [sections] = useLoad(() => get<any[]>("/sections"));
  const [key, setKey] = useState("main");
  const [menu, , setMenu] = useLoad(() => get<{ key: string; name: string; items: Item[] }>(`/menus/${key}`), [key]);
  const [dirty, setDirty] = useState(false);
  const { run, busy } = useAction();
  if (!menus || !sections) return <Loading />;
  const items = menu?.items || [];
  const setItems = (list: Item[]) => { setMenu({ ...menu!, items: list }); setDirty(true); };
  const move = (i: number, d: number) => { const c = [...items]; [c[i], c[i + d]] = [c[i + d], c[i]]; setItems(c); };
  const save = () => run(() => put(`/menus/${key}`, menu).then((m) => { setMenu(m); setDirty(false); reloadMenus(); }), "মেনু সংরক্ষণ হয়েছে। সাইটে কয়েক সেকেন্ডে দেখা যাবে।");
  return (
    <>
      <PageHead title="মেনু ও মেগা মেনু" sub="হেডার, মেগা মেনু, ফুটার ও মোবাইল ট্যাবের সব লিংক এখান থেকে বদলানো যায়।">
        <Btn onClick={save} disabled={!dirty || busy}>{busy ? "সংরক্ষণ হচ্ছে…" : "মেনু সংরক্ষণ করুন"}</Btn>
      </PageHead>
      <div className="flex flex-wrap gap-2 mb-4">
        {menus.map((m) => <button key={m.key} onClick={() => { if (dirty && !confirmAsk("সংরক্ষণ না করা পরিবর্তন হারিয়ে যাবে। এগোবেন?")) return; setDirty(false); setKey(m.key); }} className={`rounded-full px-4 py-1.5 text-sm font-semibold ${m.key === key ? "bg-brand text-white" : "bg-white border border-rule"}`}>{m.name} ({bnInt(m.count)})</button>)}
      </div>
      <div className="card p-4">
        {NOTE[key] && <p className="text-sm text-ink2 bg-g50 rounded-md px-3 py-2 mb-3">{NOTE[key]}</p>}
        {!menu || menu.key !== key ? <Loading /> : (
          <>
            {items.map((it, i) => <Row key={i} it={it} sections={sections} depth={0} onChange={(x) => setItems(items.map((y, j) => (j === i ? x : y)))} onRemove={() => setItems(items.filter((_, j) => j !== i))} onMove={(d) => move(i, d)} canUp={i > 0} canDown={i < items.length - 1} />)}
            <div className="mt-3"><Btn kind="soft" onClick={() => setItems([...items, blank()])}>+ নতুন আইটেম</Btn></div>
          </>
        )}
      </div>
    </>
  );
}
