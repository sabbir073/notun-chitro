"use client";
import { bnInt } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge } from "@/components/ui";

const KIND: Record<string, string> = { tag: "ট্যাগ", topic: "বিষয়", event: "ঘটনাপ্রবাহ" };
export default function Tags() {
  return (
    <Crud<any>
      title="ট্যাগ, বিষয় ও ঘটনা" sub="“ট্রেন্ডিং” চালু করলে হেডারের ট্রেন্ডিং সারিতে দেখাবে। ঘটনাপ্রবাহ হলে টাইমলাইন পাতা তৈরি হয়।"
      path="/tags" blank={{ kind: "tag", is_trending: false, trending_sort: 0 }}
      fields={[
        { key: "name", label: "নাম" },
        { key: "slug", label: "ঠিকানা (slug)", help: "খালি রাখলে নিজে তৈরি হবে" },
        { key: "kind", label: "ধরন", type: "select", options: Object.entries(KIND).map(([value, label]) => ({ value, label })) },
        { key: "cover_media_id", label: "কভার ছবি", type: "media" },
        { key: "intro", label: "ভূমিকা", type: "textarea" },
        { key: "is_trending", label: "ট্রেন্ডিং সারিতে দেখান", type: "bool" },
        { key: "trending_sort", label: "ট্রেন্ডিং ক্রম", type: "number" },
      ]}
      cols={[
        { head: "নাম", cell: (r) => <b>{r.name}</b> },
        { head: "ধরন", cell: (r) => <Badge tone={r.kind === "event" ? "blue" : "gray"}>{KIND[r.kind] || r.kind}</Badge> },
        { head: "ঠিকানা", cell: (r) => <code className="text-[13px]">/topic/{r.slug}</code> },
        { head: "খবর", cell: (r) => bnInt(r.articles) },
        { head: "ট্রেন্ডিং", cell: (r) => (r.is_trending ? <Badge tone="red">ট্রেন্ডিং</Badge> : "") },
      ]}
    />
  );
}
