"use client";
import { useEffect, useState } from "react";
import { get, thumb, when } from "@/lib/api";
import { Empty, Modal } from "@/components/ui";

export type ArticleRow = { id: number; headline: string; status: string; section: string; image: string; published_at: string | null };

/** Modal to search published articles and choose one. */
export function ArticlePicker({ onPick, onClose }: { onPick: (a: ArticleRow) => void; onClose: () => void }) {
  const [q, setQ] = useState("");
  const [items, setItems] = useState<ArticleRow[] | null>(null);
  useEffect(() => {
    const t = setTimeout(() => get(`/articles?status=published&per=20&q=${encodeURIComponent(q)}`).then((d) => setItems(d.items)).catch(() => setItems([])), 250);
    return () => clearTimeout(t);
  }, [q]);
  return (
    <Modal title="খবর বাছুন" onClose={onClose}>
      <input className="inp mb-3" placeholder="শিরোনাম দিয়ে খুঁজুন…" value={q} onChange={(e) => setQ(e.target.value)} autoFocus />
      <div className="max-h-[55vh] overflow-y-auto">
        {items && !items.length && <Empty>কিছু পাওয়া যায়নি।</Empty>}
        {items?.map((a) => (
          <button key={a.id} onClick={() => onPick(a)} className="w-full text-left flex gap-3 items-center py-2 px-1 border-b border-rule hover:bg-g50">
            {a.image ? <img src={thumb(a.image, 96, 60)} alt="" className="w-12 h-[30px] object-cover rounded" /> : <span className="w-12 h-[30px] bg-bg rounded" />}
            <span className="flex-1 font-semibold text-sm">{a.headline}</span>
            <span className="text-xs text-ink3 whitespace-nowrap">{a.section} · {when(a.published_at)}</span>
          </button>
        ))}
      </div>
    </Modal>
  );
}
