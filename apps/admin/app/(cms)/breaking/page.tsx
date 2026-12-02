"use client";
import { when } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge } from "@/components/ui";

export default function Breaking() {
  return (
    <Crud<any>
      title="ব্রেকিং নিউজ" sub="হেডারের ব্রেকিং টিকার ও লাল ব্যানার। সংরক্ষণের কয়েক সেকেন্ডের মধ্যে সাইটে দেখা যায়।"
      path="/breaking" blank={{ show_ticker: true, show_banner: false, send_push: false, is_active: true, url: "" }} addLabel="+ নতুন ব্রেকিং"
      fields={[
        { key: "text", label: "ব্রেকিং লেখা", type: "textarea" },
        { key: "url", label: "লিংক (ঐচ্ছিক)", help: "যেমন: /national/123/slug" },
        { key: "expires_at", label: "মেয়াদ শেষ (ঐচ্ছিক)", type: "datetime" },
        { key: "show_ticker", label: "টিকারে দেখান", type: "bool" },
        { key: "show_banner", label: "লাল ব্যানারে দেখান", type: "bool" },
        { key: "send_push", label: "পুশ নোটিফিকেশনও পাঠান", type: "bool", show: (r) => !r.id },
        { key: "is_active", label: "সক্রিয়", type: "bool", show: (r) => !!r.id },
      ]}
      cols={[
        { head: "লেখা", cell: (r) => <b>{r.text}</b> },
        { head: "কোথায়", cell: (r) => <span className="inline-flex gap-1">{r.show_ticker && <Badge>টিকার</Badge>}{r.show_banner && <Badge tone="red">ব্যানার</Badge>}</span> },
        { head: "সময়", cell: (r) => <span className="text-ink3 whitespace-nowrap">{when(r.created_at)}</span> },
        { head: "অবস্থা", cell: (r) => (r.is_active ? <Badge tone="green">চলছে</Badge> : <Badge>বন্ধ</Badge>) },
      ]}
    />
  );
}
