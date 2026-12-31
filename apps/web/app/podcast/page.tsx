import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, MediaGrid, PageTitle, pageNum } from "@/components/Listing";
import { Pager } from "@/components/ui";

export const metadata: Metadata = { title: "পডকাস্ট", description: "শুনুন আজকের আলোকিত সকালের পডকাস্ট।", alternates: { canonical: "/podcast" } };
type Props = { searchParams: Promise<{ page?: string }> };

export default async function Page({ searchParams }: Props) {
  const page = pageNum((await searchParams).page);
  const [d, boot, popular] = await Promise.all([
    api<{ items: Card[]; has_more: boolean }>(`/latest?page=${page}&per=24&type=podcast`, { revalidate: 60 }),
    getBootstrap(),
    api<Card[]>("/popular", { revalidate: 300 }),
  ]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "পডকাস্ট" }]} />
      <PageTitle title="পডকাস্ট" sub="শুনুন আজকের আলোকিত সকালের পডকাস্ট।" />
      {!d.items.length && <p className="text-ink3 py-16 text-center">এখানে এখনো কিছু নেই।</p>}<MediaGrid items={d.items} kind="podcast" /><Pager base="/podcast" page={page} hasMore={d.has_more} />
    </div>
  );
}
