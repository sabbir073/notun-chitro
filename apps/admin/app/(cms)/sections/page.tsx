"use client";
import { bnInt, get, post } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge, Btn, useAction } from "@/components/ui";

type S = { id: number; parent_id: number | null; slug: string; name: string; sort: number; is_active: boolean; articles: number };

function Move({ r, all, reload }: { r: S; all: S[]; reload: () => void }) {
  const { run } = useAction();
  const sib = all.filter((x) => x.parent_id === r.parent_id).sort((a, b) => a.sort - b.sort);
  const i = sib.findIndex((x) => x.id === r.id);
  const move = (dir: number) => {
    const ids = sib.map((x) => x.id);
    [ids[i], ids[i + dir]] = [ids[i + dir], ids[i]];
    run(() => post("/sections/reorder", { ids })).then(reload);
  };
  return <><Btn kind="ghost" small disabled={i <= 0} onClick={() => move(-1)} aria-label="ওপরে">↑</Btn><Btn kind="ghost" small disabled={i >= sib.length - 1} onClick={() => move(1)} aria-label="নিচে">↓</Btn></>;
}

export default function Sections() {
  let all: S[] = [];
  return (
    <Crud<S>
      title="বিভাগ (ক্যাটাগরি)" sub="সাইটের সব বিভাগ ও উপবিভাগ। ঠিকানা (slug) ইংরেজিতে দিন, যেমন: national"
      path="/sections" blank={{ is_active: true, parent_id: null } as any}
      pick={(d: S[]) => { all = d; const tops = d.filter((x) => !x.parent_id); return tops.flatMap((t) => [t, ...d.filter((c) => c.parent_id === t.id)]); }}
      ctxLoader={() => get("/sections").then((sections) => ({ sections }))}
      fields={[
        { key: "name", label: "নাম (বাংলা)" },
        { key: "slug", label: "ঠিকানা (slug)", help: "ইংরেজি ছোট হাতের অক্ষর ও হাইফেন। খালি রাখলে নিজে তৈরি হবে।" },
        { key: "parent_id", label: "মূল বিভাগ", type: "select", nullable: true, options: (c) => (c.sections as S[]).filter((x) => !x.parent_id).map((x) => ({ value: x.id, label: x.name })) },
        { key: "color", label: "রং (ঐচ্ছিক)", type: "color" },
        { key: "description", label: "বিবরণ", type: "textarea" },
        { key: "seo_title", label: "SEO শিরোনাম" },
        { key: "seo_desc", label: "SEO বিবরণ" },
        { key: "is_active", label: "সক্রিয়", type: "bool" },
      ]}
      cols={[
        { head: "নাম", cell: (r) => <span className={r.parent_id ? "pl-6 text-ink2" : "font-bold"}>{r.parent_id ? "↳ " : ""}{r.name}</span> },
        { head: "ঠিকানা", cell: (r) => <code className="text-[13px]">/{r.slug}</code> },
        { head: "খবর", cell: (r) => bnInt(r.articles) },
        { head: "অবস্থা", cell: (r) => (r.is_active ? <Badge tone="green">সক্রিয়</Badge> : <Badge>বন্ধ</Badge>) },
      ]}
      extra={(r, reload) => <Move r={r} all={all} reload={reload} />}
    />
  );
}
