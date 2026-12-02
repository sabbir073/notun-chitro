"use client";
import { bnInt, get, thumb } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge } from "@/components/ui";

export default function Ads() {
  return (
    <Crud<any>
      title="বিজ্ঞাপন" sub="প্রতিটি জায়গায় (স্লট) ছবি বা HTML/AdSense কোড বসান। সব বিজ্ঞাপন একসঙ্গে বন্ধ করতে: সেটিংস → বিজ্ঞাপন।"
      path="/ads" blank={{ kind: "image", device: "all", priority: 0, is_active: true, is_sponsored: false, target_url: "", html: "", slot: "header_leaderboard" }} addLabel="+ নতুন বিজ্ঞাপন"
      ctxLoader={() => get("/ad-slots").then((slots) => ({ slots }))}
      fields={[
        { key: "name", label: "নাম (অভ্যন্তরীণ)" },
        { key: "slot", label: "জায়গা (স্লট)", type: "select", options: (c) => c.slots.map((s: any) => ({ value: s.key, label: `${s.label} (${s.size})` })) },
        { key: "kind", label: "ধরন", type: "select", options: [{ value: "image", label: "ছবি ব্যানার" }, { value: "html", label: "HTML / AdSense কোড" }] },
        { key: "device", label: "ডিভাইস", type: "select", options: [{ value: "all", label: "সব" }, { value: "desktop", label: "শুধু ডেস্কটপ" }, { value: "mobile", label: "শুধু মোবাইল" }] },
        { key: "media_id", label: "ব্যানার ছবি", type: "media", previewKey: "media_key", show: (r) => r.kind === "image" },
        { key: "target_url", label: "ক্লিক করলে যাবে", show: (r) => r.kind === "image" },
        { key: "html", label: "বিজ্ঞাপনের কোড", type: "html", show: (r) => r.kind === "html" },
        { key: "starts_at", label: "শুরু", type: "datetime" },
        { key: "ends_at", label: "শেষ", type: "datetime" },
        { key: "priority", label: "অগ্রাধিকার (বড় সংখ্যা আগে)", type: "number" },
        { key: "is_sponsored", label: "“স্পনসর্ড” লেবেল", type: "bool" },
        { key: "is_active", label: "সক্রিয়", type: "bool" },
      ]}
      cols={[
        { head: "", cell: (r) => (r.media_key ? <img src={thumb(r.media_key, 160, 60)} alt="" className="w-[110px] h-[42px] object-cover rounded border border-rule" /> : <Badge>HTML</Badge>) },
        { head: "নাম", cell: (r) => <b>{r.name}</b> },
        { head: "স্লট", cell: (r, c) => c.slots.find((s: any) => s.key === r.slot)?.label || r.slot },
        { head: "দেখানো / ক্লিক", cell: (r) => `${bnInt(r.impressions)} / ${bnInt(r.clicks)}` },
        { head: "অবস্থা", cell: (r) => (r.is_active ? <Badge tone="green">চলছে</Badge> : <Badge>বন্ধ</Badge>) },
      ]}
    />
  );
}
