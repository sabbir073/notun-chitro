import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, MediaGrid, PageTitle, pageNum } from "@/components/Listing";
import { Pager } from "@/components/ui";

export const metadata: Metadata = { title: "ভিডিও", description: "ভিডিও প্রতিবেদন ও সাক্ষাৎকার।", alternates: { canonical: "/video" } };
type Props = { searchParams: Promise<{ page?: string }> };

export default async function Page({ searchParams }: Props) {
  const page = pageNum((await searchParams).page);
  const [d, boot, popular] = await Promise.all([
    api<{ items: Card[]; has_more: boolean }>(`/latest?page=${page}&per=24&type=video`, { revalidate: 60 }),
    getBootstrap(),
    api<Card[]>("/popular", { revalidate: 300 }),
  ]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "ভিডিও" }]} />
      <PageTitle title="ভিডিও" sub="ভিডিও প্রতিবেদন ও সাক্ষাৎকার।" />
      {!d.items.length && <p className="text-ink3 py-16 text-center">এখানে এখনো কিছু নেই।</p>}<MediaGrid items={d.items} kind="video" /><Pager base="/video" page={page} hasMore={d.has_more} />
    </div>
  );
}
