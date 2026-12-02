"use client";
import Link from "next/link";
import { useState } from "react";
import { bnInt, get } from "@/lib/api";
import { Loading, PageHead, Table, useLoad } from "@/components/ui";

type NV = { name: string; n: number };
const SOURCE: Record<string, string> = { direct: "সরাসরি", search: "সার্চ ইঞ্জিন", social: "সামাজিক মাধ্যম", other: "অন্য সাইট", internal: "সাইটের ভেতর" };
const DEVICE: Record<string, string> = { mobile: "মোবাইল", desktop: "ডেস্কটপ", tablet: "ট্যাবলেট" };

function Bars({ title, rows, labels }: { title: string; rows: NV[]; labels?: Record<string, string> }) {
  const total = rows.reduce((s, r) => s + Number(r.n), 0) || 1;
  return (
    <div className="card p-4">
      <div className="font-bold mb-3">{title}</div>
      {!rows.length && <p className="text-ink3 text-sm py-3">এখনো তথ্য নেই।</p>}
      {rows.map((r) => (
        <div key={r.name} className="mb-2.5">
          <div className="flex justify-between text-sm"><span className="font-semibold truncate pr-3">{labels?.[r.name] || r.name || "(অজানা)"}</span><span className="text-ink2 whitespace-nowrap">{bnInt(Number(r.n))} · {bnInt(Math.round((Number(r.n) / total) * 100))}%</span></div>
          <div className="h-1.5 bg-bg rounded mt-1"><div className="h-full bg-accent rounded" style={{ width: (Number(r.n) / total) * 100 + "%" }} /></div>
        </div>
      ))}
    </div>
  );
}

export default function Analytics() {
  const [days, setDays] = useState(7);
  const [d] = useLoad(() => get("/analytics?days=" + days), [days]);
  if (!d) return <Loading />;
  const max = Math.max(1, ...d.daily.map((x: any) => Number(x.views)));
  const views = d.daily.reduce((s: number, x: any) => s + Number(x.views), 0);
  const sessions = d.daily.reduce((s: number, x: any) => s + Number(x.sessions), 0);
  const stat = (label: string, n: number) => <div className="card p-4"><div className="text-ink2 text-sm font-semibold">{label}</div><div className="text-[28px] font-bold text-brand leading-tight">{bnInt(n)}</div></div>;
  return (
    <>
      <PageHead title="অ্যানালিটিক্স" sub="নিজস্ব পরিসংখ্যান: পাঠকের কোনো ব্যক্তিগত তথ্য রাখা হয় না। বিস্তারিত বিশ্লেষণের জন্য GA4 ব্যবহার করুন (সেটিংস → অ্যানালিটিক্স)।">
        <select className="inp !w-auto" value={days} onChange={(e) => setDays(Number(e.target.value))} aria-label="সময়কাল">
          <option value={1}>আজ</option><option value={7}>গত ৭ দিন</option><option value={30}>গত ৩০ দিন</option><option value={90}>গত ৯০ দিন</option>
        </select>
      </PageHead>
      <div className="grid grid-cols-2 lg:grid-cols-6 gap-3">
        {stat("এখন পড়ছেন", d.live_readers)}
        {stat("মোট ভিউ", views)}
        {stat("ভিজিট", sessions)}
        {stat("মন্তব্য", d.comments)}
        {stat("নিবন্ধিত পাঠক", d.readers)}
        {stat("পুশ সাবস্ক্রাইবার", d.push_subscribers)}
      </div>
      <div className="card p-4 mt-4">
        <div className="font-bold mb-3">প্রতিদিনের ভিউ</div>
        <div className="flex items-end gap-1 h-[130px]">
          {d.daily.map((x: any) => (
            <div key={x.day} className="flex-1 flex flex-col items-center justify-end h-full min-w-0" title={x.day + ": " + x.views}>
              <span className="w-full bg-accent/85 rounded-t-sm min-h-[2px]" style={{ height: (Number(x.views) / max) * 100 + "%" }} />
              {d.daily.length <= 31 && <span className="text-[10px] text-ink3 mt-1">{bnInt(Number(x.day.slice(8)))}</span>}
            </div>
          ))}
        </div>
      </div>
      <div className="grid lg:grid-cols-3 gap-4 mt-4">
        <Bars title="পাঠক কোথা থেকে আসছেন" rows={d.sources} labels={SOURCE} />
        <Bars title="ডিভাইস" rows={d.devices} labels={DEVICE} />
        <Bars title="বিভাগ অনুযায়ী ভিউ" rows={d.sections} />
        <Bars title="শীর্ষ রেফারার সাইট" rows={d.referrers} />
        <Bars title="পাঠক যা খুঁজছেন" rows={d.searches} />
        <Bars title="শেয়ার" rows={d.shares} />
      </div>
      <h2 className="font-bold text-lg mt-6 mb-2">শীর্ষ খবর</h2>
      <Table rows={d.top_articles} rowKey={(r: any) => r.id} cols={[
        { head: "শিরোনাম", cell: (r: any) => <Link href={"/articles/" + r.id} className="font-semibold hover:text-accent">{r.headline}</Link> },
        { head: "লেখক", cell: (r: any) => r.author || "" },
        { head: "ভিউ", cell: (r: any) => bnInt(Number(r.views)) },
        { head: "পুরো পড়েছেন", cell: (r: any) => bnInt(Number(r.reads)) },
      ]} />
      <h2 className="font-bold text-lg mt-6 mb-2">প্রতিবেদকদের পরিসংখ্যান</h2>
      <Table rows={d.reporters} rowKey={(r: any) => r.id} cols={[
        { head: "নাম", cell: (r: any) => <b>{r.name}</b> },
        { head: "ভূমিকা", cell: (r: any) => r.role },
        { head: "প্রকাশিত", cell: (r: any) => bnInt(Number(r.published)) },
        { head: "চলমান খসড়া", cell: (r: any) => bnInt(Number(r.in_progress)) },
        { head: "ভিউ", cell: (r: any) => bnInt(Number(r.views)) },
        { head: "খবরপ্রতি গড় ভিউ", cell: (r: any) => (Number(r.published) ? bnInt(Math.round(Number(r.views) / Number(r.published))) : "–") },
      ]} />
    </>
  );
}
