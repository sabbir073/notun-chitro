"use client";
import Link from "next/link";
import { bnInt, get, when } from "@/lib/api";
import { Badge, Loading, PageHead, useLoad } from "@/components/ui";
import { useMe } from "@/components/Shell";

export default function Dashboard() {
  const { me, can } = useMe();
  const [d] = useLoad(() => get("/dashboard"));
  if (!d) return <Loading />;
  const max = Math.max(1, ...d.per_minute);
  const stat = (label: string, n: number, href?: string) => (
    <Link href={href || "#"} className="card p-4 block hover:border-accent">
      <div className="text-ink2 text-sm font-semibold">{label}</div>
      <div className="text-[30px] font-bold text-brand leading-tight">{bnInt(n)}</div>
    </Link>
  );
  return (
    <>
      <PageHead title={`স্বাগতম, ${me.name}`} sub="আজকের নিউজরুমের অবস্থা">
        {can("article.create") && <Link href="/articles/new" className="rounded-md bg-brand text-white font-semibold px-4 py-2 text-sm">+ নতুন খবর</Link>}
      </PageHead>
      <div className="grid grid-cols-2 lg:grid-cols-6 gap-3">
        {stat("এখন পড়ছেন", d.live_readers)}
        {stat("আজকের ভিউ", d.views_today)}
        {stat("আজ প্রকাশিত", d.published_today, "/articles?status=published")}
        {stat("রিভিউর অপেক্ষায়", d.review, "/articles?status=review")}
        {stat("নির্ধারিত", d.scheduled, "/articles?status=scheduled")}
        {stat("আমার খসড়া", d.drafts, "/articles?status=draft")}
      </div>
      <div className="card p-4 mt-4">
        <div className="font-bold mb-3">গত ৬০ মিনিটের পাঠক</div>
        <div className="flex items-end gap-[3px] h-[90px]" aria-hidden>
          {d.per_minute.map((v: number, i: number) => <span key={i} className="flex-1 bg-accent/80 rounded-t-sm min-h-[2px]" style={{ height: `${(v / max) * 100}%` }} />)}
        </div>
      </div>
      <div className="grid lg:grid-cols-2 gap-4 mt-4">
        <div className="card p-4">
          <div className="font-bold mb-2">রিভিউর অপেক্ষায়</div>
          {!d.review_queue?.length && <p className="text-ink3 text-sm py-4">কোনো খবর অপেক্ষায় নেই।</p>}
          {d.review_queue?.map((r: any) => (
            <Link key={r.id} href={`/articles/${r.id}`} className="block py-2 border-t border-rule first:border-0 hover:text-accent">
              <div className="font-semibold">{r.headline}</div>
              <div className="text-xs text-ink3">{r.author} · {when(r.updated_at)}</div>
            </Link>
          ))}
        </div>
        <div className="card p-4">
          <div className="font-bold mb-2">আজকের শীর্ষ খবর</div>
          {!d.top?.length && <p className="text-ink3 text-sm py-4">এখনো তথ্য নেই।</p>}
          {d.top?.map((r: any, i: number) => (
            <Link key={r.id} href={`/articles/${r.id}`} className="flex gap-3 py-2 border-t border-rule first:border-0 hover:text-accent">
              <span className="font-bold text-danger w-5">{bnInt(i + 1)}</span>
              <span className="flex-1 font-semibold">{r.headline}</span>
              <Badge tone="green">{bnInt(r.views)}</Badge>
            </Link>
          ))}
        </div>
      </div>
    </>
  );
}
