import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, MediaGrid, PageTitle, pageNum } from "@/components/Listing";
import { Pager } from "@/components/ui";

export const metadata: Metadata = { title: "মতামত", description: "কলাম, সম্পাদকীয় ও বিশ্লেষণ।", alternates: { canonical: "/opinion" } };
type Props = { searchParams: Promise<{ page?: string }> };

export default async function Page({ searchParams }: Props) {
  const page = pageNum((await searchParams).page);
  const [d, boot, popular] = await Promise.all([
    api<{ items: Card[]; has_more: boolean }>(`/latest?page=${page}&per=24&type=opinion`, { revalidate: 60 }),
    getBootstrap(),
    api<Card[]>("/popular", { revalidate: 300 }),
  ]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "মতামত" }]} />
      <PageTitle title="মতামত" sub="কলাম, সম্পাদকীয় ও বিশ্লেষণ।" />
      <ListingLayout items={d.items} base="/opinion" page={page} hasMore={d.has_more} boot={boot} popular={popular} />
    </div>
  );
}
