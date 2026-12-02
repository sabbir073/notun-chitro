"use client";
import { useState } from "react";
import { post } from "@/lib/api";
import { Btn, useAction } from "@/components/ui";

type Kind = "headlines" | "summary" | "seo" | "tags" | "proofread" | "context";
const KINDS: [Kind, string][] = [["headlines", "শিরোনাম"], ["summary", "সারসংক্ষেপ"], ["seo", "SEO"], ["tags", "ট্যাগ"], ["proofread", "বানান"], ["context", "প্রেক্ষাপট"]];

/**
 * AI suggestions for the story being edited. Every suggestion is only shown;
 * nothing changes in the story until the editor presses "ব্যবহার করুন".
 */
export function AiPanel({ headline, getText, onApply, onTag }: {
  headline: string; getText: () => string;
  onApply: (patch: Record<string, any>, note: string) => void;
  onTag: (t: { id: number; name: string }) => void;
}) {
  const [kind, setKind] = useState<Kind | "">("");
  const [res, setRes] = useState<any>(null);
  const { run, busy } = useAction();
  const ask = async (k: Kind) => {
    setKind(k); setRes(null);
    const r = await run(() => post("/ai/assist", { kind: k, headline, text: getText() }));
    if (r) setRes(r);
  };
  const use = "text-accent font-bold text-[13px] whitespace-nowrap";
  return (
    <>
      <div className="flex flex-wrap gap-1.5">
        {KINDS.map(([k, label]) => <Btn key={k} kind={kind === k ? "primary" : "soft"} small disabled={busy} onClick={() => ask(k)}>{label}</Btn>)}
      </div>
      {busy && <p className="text-sm text-ink3">এআই ভাবছে…</p>}
      {res && kind === "headlines" && (res.headlines || []).map((h: string, i: number) => (
        <div key={i} className="flex gap-2 items-start border-t border-rule pt-2 text-sm"><span className="flex-1">{h}</span><button type="button" className={use} onClick={() => onApply({ headline: h }, "শিরোনাম বসানো হয়েছে")}>ব্যবহার করুন</button></div>
      ))}
      {res && kind === "summary" && (
        <div className="border-t border-rule pt-2 text-sm"><p>{res.summary}</p><button type="button" className={use + " mt-1"} onClick={() => onApply({ summary: res.summary }, "সারসংক্ষেপ বসানো হয়েছে")}>ব্যবহার করুন</button></div>
      )}
      {res && kind === "seo" && (
        <div className="border-t border-rule pt-2 text-sm flex flex-col gap-1">
          <p><b>SEO শিরোনাম:</b> {res.seo_title}</p><p><b>বিবরণ:</b> {res.seo_desc}</p><p><b>সোশ্যাল:</b> {res.social_title}</p>
          <button type="button" className={use + " self-start"} onClick={() => onApply({ seo_title: res.seo_title || "", seo_desc: res.seo_desc || "", social_title: res.social_title || "" }, "SEO তথ্য বসানো হয়েছে")}>তিনটিই ব্যবহার করুন</button>
        </div>
      )}
      {res && kind === "tags" && (
        <div className="border-t border-rule pt-2 flex flex-wrap gap-1.5">
          {(res.tags || []).map((t: any) => <button type="button" key={t.name} title={t.id ? "আগে থেকে আছে" : "নতুন ট্যাগ তৈরি হবে"} onClick={() => onTag(t)} className="rounded-full border border-rule px-3 py-0.5 text-[13px] font-semibold hover:bg-g50">+ {t.name}{!t.id && " ✦"}</button>)}
          <p className="text-xs text-ink3 w-full">✦ চিহ্নিত ট্যাগ নতুন তৈরি হবে।</p>
        </div>
      )}
      {res && kind === "proofread" && (
        <div className="border-t border-rule pt-2 text-sm flex flex-col gap-2">
          {!(res.issues || []).length && <p className="text-accent font-semibold">কোনো ভুল পাওয়া যায়নি।</p>}
          {(res.issues || []).map((x: any, i: number) => <p key={i}><s className="text-danger">{x.wrong}</s> → <b>{x.right}</b>{x.why && <span className="text-ink3"> ({x.why})</span>}</p>)}
          {(res.issues || []).length > 0 && <p className="text-xs text-ink3">লেখায় নিজে মিলিয়ে ঠিক করুন; এআই লেখা বদলায় না।</p>}
        </div>
      )}
      {res && kind === "context" && (
        <div className="border-t border-rule pt-2 text-sm">
          <ul className="list-disc pl-5 flex flex-col gap-1">{(res.context || []).map((c: string, i: number) => <li key={i}>{c}</li>)}</ul>
          <button type="button" className={use + " mt-1"} onClick={() => onApply({ __context: res.context || [] }, "প্রেক্ষাপট বক্সে বসানো হয়েছে। প্রকাশের আগে যাচাই করুন।")}>প্রেক্ষাপট বক্সে বসান</button>
        </div>
      )}
      <p className="text-xs text-ink3">এআই শুধু পরামর্শ দেয়। তথ্য যাচাই ও সিদ্ধান্ত সম্পাদকের।</p>
    </>
  );
}
