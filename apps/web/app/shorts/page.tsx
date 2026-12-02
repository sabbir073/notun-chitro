import type { Metadata } from "next";
import Link from "next/link";
import { api } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, PageTitle, pageNum } from "@/components/Listing";
import { Pager, Thumb } from "@/components/ui";
import { IconPlay } from "@/components/Icons";

export const metadata: Metadata = { title: "শর্টস", description: "এক মিনিটের ছোট ভিডিওতে খবর।", alternates: { canonical: "/shorts" } };

export default async function Page({ searchParams }: { searchParams: Promise<{ page?: string }> }) {
  const page = pageNum((await searchParams).page);
  const d = await api<{ items: Card[]; has_more: boolean }>(`/latest?page=${page}&per=24&type=shorts`, { revalidate: 60 });
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "ভিডিও", href: "/video" }, { name: "শর্টস" }]} />
      <PageTitle title="শর্টস" sub="এক মিনিটের ছোট ভিডিওতে খবর।" />
      {!d.items.length && <p className="text-ink3 py-16 text-center">এখানে এখনো কিছু নেই।</p>}
      <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4">
        {d.items.map((a) => (
          <Link key={a.id} href={`/shorts/${a.id}`} className="relative block rounded-lg overflow-hidden">
            <Thumb img={a.image} w={360} h={640} alt={a.headline} sizes="(max-width:768px) 50vw, 200px" />
            <span className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent" />
            <span className="absolute left-2 top-2 w-8 h-8 rounded-full bg-breaking text-white grid place-items-center"><IconPlay width={14} height={14} /></span>
            <span className="absolute left-2.5 right-2.5 bottom-2.5 text-white text-sm font-semibold leading-snug clamp-3">{a.headline}</span>
          </Link>
        ))}
      </div>
      <Pager base="/shorts" page={page} hasMore={d.has_more} />
    </div>
  );
}
