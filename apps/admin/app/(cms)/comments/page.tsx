"use client";
import { useState } from "react";
import { bnInt, get, post, when } from "@/lib/api";
import { Badge, Btn, Empty, Loading, PageHead, useAction, useLoad } from "@/components/ui";

const TABS = [["pending", "অপেক্ষমাণ"], ["approved", "অনুমোদিত"], ["rejected", "প্রত্যাখ্যাত"], ["spam", "স্প্যাম"]];
export default function Comments() {
  const [status, setStatus] = useState("pending");
  const [d, reload] = useLoad(() => get(`/comments?status=${status}`), [status]);
  const [sel, setSel] = useState<number[]>([]);
  const { run } = useAction();
  const act = (ids: number[], st: string) => run(() => post("/comments/moderate", { ids, status: st }), "হালনাগাদ হয়েছে").then(() => { setSel([]); reload(); });
  return (
    <>
      <PageHead title="মন্তব্য" sub="ঝুঁকির স্কোর বেশি এমন মন্তব্য আগে দেখায়।">
        {sel.length > 0 && <><Btn onClick={() => act(sel, "approved")}>{`✓ ${bnInt(sel.length)}টি অনুমোদন`}</Btn><Btn kind="danger" onClick={() => act(sel, "rejected")}>প্রত্যাখ্যান</Btn></>}
      </PageHead>
      <div className="flex gap-2 mb-4">
        {TABS.map(([k, l]) => <button key={k} onClick={() => { setStatus(k); setSel([]); }} className={`rounded-full px-4 py-1.5 text-sm font-semibold ${status === k ? "bg-brand text-white" : "bg-white border border-rule"}`}>{l} {d?.counts?.[k] ? `(${bnInt(d.counts[k])})` : ""}</button>)}
      </div>
      {!d ? <Loading /> : !d.items.length ? <div className="card"><Empty>এই তালিকায় কোনো মন্তব্য নেই।</Empty></div> : (
        <div className="flex flex-col gap-2">
          {d.items.map((c: any) => (
            <div key={c.id} className="card p-4 flex gap-3">
              <input type="checkbox" className="w-4 h-4 mt-1 accent-[#078a3b]" checked={sel.includes(c.id)} onChange={() => setSel((s) => (s.includes(c.id) ? s.filter((x) => x !== c.id) : [...s, c.id]))} aria-label="বাছুন" />
              <div className="flex-1 min-w-0">
                <div className="text-xs text-ink3 flex flex-wrap gap-x-3"><b className="text-ink">{c.name}</b><span>{when(c.created_at)}</span><span className="truncate">খবর: {c.headline}</span>{c.risk_score >= 0.5 && <Badge tone="red">ঝুঁকি {bnInt(Math.round(c.risk_score * 100))}%</Badge>}</div>
                <p className="mt-1 whitespace-pre-wrap">{c.body}</p>
              </div>
              <div className="flex flex-col gap-1.5">
                {status !== "approved" && <Btn small onClick={() => act([c.id], "approved")}>অনুমোদন</Btn>}
                {status !== "rejected" && <Btn small kind="ghost" onClick={() => act([c.id], "rejected")}>প্রত্যাখ্যান</Btn>}
                {status !== "spam" && <Btn small kind="ghost" onClick={() => act([c.id], "spam")}>স্প্যাম</Btn>}
              </div>
            </div>
          ))}
        </div>
      )}
    </>
  );
}
