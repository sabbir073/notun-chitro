"use client";
import { when } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge } from "@/components/ui";

export default function Pages() {
  return (
    <Crud<any>
      title="স্থির পাতা" sub="আমাদের সম্পর্কে, যোগাযোগ, গোপনীয়তা নীতি ইত্যাদি। ঠিকানা হবে /page/slug"
      path="/pages" blank={{ is_active: true, body_html: "<p></p>" }}
      fields={[
        { key: "title", label: "শিরোনাম" },
        { key: "slug", label: "ঠিকানা (slug)" },
        { key: "body_html", label: "লেখা (HTML)", type: "html", help: "<p>, <h2>, <ul>, <a> ইত্যাদি ব্যবহার করা যাবে। ক্ষতিকর কোড নিজে থেকে বাদ যায়।" },
        { key: "seo_desc", label: "SEO বিবরণ", wide: true },
        { key: "is_active", label: "প্রকাশিত", type: "bool" },
      ]}
      cols={[
        { head: "শিরোনাম", cell: (r) => <b>{r.title}</b> },
        { head: "ঠিকানা", cell: (r) => <code className="text-[13px]">/page/{r.slug}</code> },
        { head: "হালনাগাদ", cell: (r) => when(r.updated_at) },
        { head: "অবস্থা", cell: (r) => (r.is_active ? <Badge tone="green">প্রকাশিত</Badge> : <Badge>বন্ধ</Badge>) },
      ]}
    />
  );
}
