import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, PageTitle, pageNum } from "@/components/Listing";
import { bnNum } from "@/lib/bn";

export const metadata: Metadata = { title: "খুঁজুন", robots: { index: false, follow: true } };
type Props = { searchParams: Promise<{ q?: string; page?: string; section?: string }> };

export default async function Page({ searchParams }: Props) {
  const sp = await searchParams;
  const q = (sp.q || "").trim().slice(0, 100);
  const page = pageNum(sp.page);
  const section = sp.section || "";
  const boot = await getBootstrap();
  const d = q.length >= 2
    ? await api<{ items: Card[]; has_more: boolean }>(`/search?q=${encodeURIComponent(q)}&page=${page}${section ? `&section=${encodeURIComponent(section)}` : ""}`, { revalidate: 60 })
    : { items: [], has_more: false };
  const base = `/search?q=${encodeURIComponent(q)}${section ? `&section=${encodeURIComponent(section)}` : ""}`;
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "খুঁজুন" }]} />
      <PageTitle title={q ? `“${q}” এর ফলাফল` : "খবর খুঁজুন"}>
        <form action="/search" className="flex flex-wrap gap-2 mt-4 max-w-[760px]" role="search">
          <input name="q" defaultValue={q} placeholder="কী খুঁজছেন? বাংলায় লিখুন" aria-label="খুঁজুন" autoFocus={!q} className="flex-1 min-w-[200px] border border-rule rounded px-4 py-2.5 bg-surface text-base" />
          <select name="section" defaultValue={section} aria-label="বিভাগ" className="border border-rule rounded px-3 py-2.5 bg-surface text-sm font-semibold">
            <option value="">সব বিভাগ</option>
            {boot.sections.filter((s) => !s.parent_id).map((s) => <option key={s.id} value={s.slug}>{s.name}</option>)}
          </select>
          <button className="bg-brand text-white rounded px-6 py-2.5 font-semibold">খুঁজুন</button>
        </form>
      </PageTitle>
      {q.length >= 2 ? (
        <ListingLayout items={d.items} base={base} page={page} hasMore={d.has_more} boot={boot} empty={`“${q}” দিয়ে কিছু পাওয়া যায়নি। অন্য বানানে বা কম শব্দে চেষ্টা করুন।`} />
      ) : (
        <div>
          <p className="text-ink3 mb-4">অন্তত {bnNum(2)}টি অক্ষর লিখুন। এখন আলোচনায়:</p>
          <ul className="flex flex-wrap gap-2">{boot.trending.map((t) => <li key={t.id}><a href={`/topic/${t.slug}`} className="bg-g50 text-brand dark:text-accent rounded-full px-4 py-1.5 text-sm font-semibold block">{t.name}</a></li>)}</ul>
        </div>
      )}
    </div>
  );
}
