"use client";
import { useEffect, useRef, useState } from "react";
import { api, get, thumb } from "@/lib/api";
import { Btn, Empty, Modal, useAction } from "@/components/ui";

export type MediaItem = { id: number; key: string; kind: string; mime: string; size: number; w: number; h: number; title: string; caption: string; credit: string; alt: string; fx: number; fy: number; uploader?: string; created_at?: string };

export function useMediaList(kind = "") {
  const [items, setItems] = useState<MediaItem[]>([]);
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [more, setMore] = useState(false);
  const load = (p = 1, text = q) => get<{ items: MediaItem[] }>(`/media?page=${p}&q=${encodeURIComponent(text)}${kind ? `&kind=${kind}` : ""}`).then((d) => {
    setItems((old) => (p === 1 ? d.items : [...old, ...d.items])); setPage(p); setMore(d.items.length >= 40);
  }).catch(() => {});
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => { const t = setTimeout(() => load(1, q), 250); return () => clearTimeout(t); }, [q]);
  return { items, q, setQ, more, next: () => load(page + 1), reload: () => load(1), setItems };
}

export function Uploader({ onDone, accept = "image/*,video/mp4,audio/*,application/pdf" }: { onDone: (m: MediaItem[]) => void; accept?: string }) {
  const ref = useRef<HTMLInputElement>(null);
  const [credit, setCredit] = useState("");
  const { run, busy } = useAction();
  const upload = (files: FileList | null) => {
    if (!files?.length) return;
    run(async () => {
      const out: MediaItem[] = [];
      for (const f of Array.from(files)) {
        const form = new FormData();
        form.append("file", f); form.append("credit", credit);
        out.push(await api<MediaItem>("/media", { method: "POST", form }));
      }
      onDone(out);
      if (ref.current) ref.current.value = "";
    }, "আপলোড হয়েছে");
  };
  return (
    <div className="flex flex-wrap items-center gap-2">
      <input className="inp !w-[220px]" placeholder="ছবির ক্রেডিট (যেমন: নিজস্ব আলোকচিত্রী)" value={credit} onChange={(e) => setCredit(e.target.value)} />
      <input ref={ref} type="file" multiple accept={accept} hidden onChange={(e) => upload(e.target.files)} />
      <Btn onClick={() => ref.current?.click()} disabled={busy}>{busy ? "আপলোড হচ্ছে…" : "⬆ ফাইল আপলোড"}</Btn>
    </div>
  );
}

export function MediaGrid({ items, onPick, selected }: { items: MediaItem[]; onPick: (m: MediaItem) => void; selected?: number[] }) {
  if (!items.length) return <Empty>কোনো মিডিয়া নেই। ওপরে আপলোড করুন।</Empty>;
  return (
    <div className="grid grid-cols-3 sm:grid-cols-4 lg:grid-cols-6 gap-3">
      {items.map((m) => (
        <button key={m.id} type="button" onClick={() => onPick(m)} title={m.title} className={`text-left rounded-md overflow-hidden border-2 bg-white ${selected?.includes(m.id) ? "border-accent ring-2 ring-accent/30" : "border-rule hover:border-accent"}`}>
          {m.kind === "image" ? <img src={thumb(m.key, 240, 160)} alt={m.alt} loading="lazy" className="w-full aspect-[3/2] object-cover bg-bg" /> : <div className="w-full aspect-[3/2] grid place-items-center bg-g50 text-brand font-bold uppercase text-sm">{m.kind}</div>}
          <div className="px-2 py-1 text-xs truncate">{m.title || m.key}</div>
        </button>
      ))}
    </div>
  );
}

/** Modal to choose (or upload) a media item. */
export function MediaPicker({ onPick, onClose, kind = "image" }: { onPick: (m: MediaItem) => void; onClose: () => void; kind?: string }) {
  const lib = useMediaList(kind);
  return (
    <Modal title="মিডিয়া বাছুন" onClose={onClose} wide>
      <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
        <input className="inp !w-[240px]" placeholder="খুঁজুন…" value={lib.q} onChange={(e) => lib.setQ(e.target.value)} />
        <Uploader onDone={(m) => (m.length === 1 ? onPick(m[0]) : lib.reload())} accept={kind === "image" ? "image/*" : undefined} />
      </div>
      <div className="max-h-[60vh] overflow-y-auto">
        <MediaGrid items={lib.items} onPick={onPick} />
        {lib.more && <div className="text-center mt-4"><Btn kind="ghost" onClick={lib.next}>আরও দেখুন</Btn></div>}
      </div>
    </Modal>
  );
}

/** Form control holding a media id, with preview. */
export function MediaInput({ value, onChange, previewKey, kind = "image" }: { value: number | null | undefined; onChange: (id: number | null, m?: MediaItem) => void; previewKey?: string | null; kind?: string }) {
  const [open, setOpen] = useState(false);
  const [key, setKey] = useState<string | null | undefined>(previewKey);
  useEffect(() => setKey(previewKey), [previewKey]);
  useEffect(() => {
    if (value && !key) get<{ items: MediaItem[] }>(`/media?id=${value}`).then((d) => setKey(d.items.find((x) => x.id === value)?.key)).catch(() => {});
  }, [value, key]);
  return (
    <div className="flex items-center gap-3">
      {value && key && kind === "image" ? <img src={thumb(key, 160, 100)} alt="" className="w-[96px] h-[60px] object-cover rounded border border-rule bg-bg" /> : <div className="w-[96px] h-[60px] rounded border border-dashed border-rule grid place-items-center text-xs text-ink3">{value ? `#${value}` : "নেই"}</div>}
      <Btn kind="ghost" small onClick={() => setOpen(true)}>{value ? "বদলান" : "বাছুন"}</Btn>
      {value ? <Btn kind="ghost" small onClick={() => { onChange(null); setKey(null); }}>সরান</Btn> : null}
      {open && <MediaPicker kind={kind} onClose={() => setOpen(false)} onPick={(m) => { onChange(m.id, m); setKey(m.key); setOpen(false); }} />}
    </div>
  );
}
