"use client";
import { bnInt } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge } from "@/components/ui";

export default function Polls() {
  return (
    <Crud<any>
      title="অনলাইন ভোট" sub="প্রতি লাইনে একটি করে উত্তর লিখুন। “প্রচ্ছদে দেখান” চালু থাকলে প্রচ্ছদের ভোট ব্লকে দেখাবে।"
      path="/polls" blank={{ is_active: true, show_on_home: true, options: [], _opts: "হ্যাঁ\nনা\nমন্তব্য নেই" }}
      toBody={(r) => {
        const old: any[] = r.options || [];
        const labels = String(r._opts ?? old.map((o) => o.label).join("\n")).split("\n").map((s) => s.trim()).filter(Boolean);
        return { ...r, options: labels.map((label, i) => ({ id: old[i]?.id || 0, label })) };
      }}
      fields={[
        { key: "question", label: "প্রশ্ন", wide: true },
        { key: "_opts", label: "উত্তরগুলো (প্রতি লাইনে একটি)", type: "textarea", show: (r) => { if (r._opts === undefined) r._opts = (r.options || []).map((o: any) => o.label).join("\n"); return true; } },
        { key: "ends_at", label: "শেষ সময় (ঐচ্ছিক)", type: "datetime" },
        { key: "is_active", label: "সক্রিয়", type: "bool" },
        { key: "show_on_home", label: "প্রচ্ছদে দেখান", type: "bool" },
      ]}
      cols={[
        { head: "প্রশ্ন", cell: (r) => <b>{r.question}</b> },
        { head: "ফলাফল", cell: (r) => <span className="text-[13px] text-ink2">{r.options.map((o: any) => `${o.label}: ${bnInt(o.votes)}`).join(" · ")}</span> },
        { head: "মোট", cell: (r) => bnInt(r.total) },
        { head: "অবস্থা", cell: (r) => <span className="inline-flex gap-1">{r.is_active ? <Badge tone="green">চলছে</Badge> : <Badge>বন্ধ</Badge>}{r.show_on_home && <Badge tone="blue">প্রচ্ছদ</Badge>}</span> },
      ]}
    />
  );
}
