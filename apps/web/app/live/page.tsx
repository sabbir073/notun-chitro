import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, MediaGrid, PageTitle, pageNum } from "@/components/Listing";
import { Pager } from "@/components/ui";

export const metadata: Metadata = { title: "লাইভ", description: "চলমান ঘটনার মুহূর্তে মুহূর্তে আপডেট।", alternates: { canonical: "/live" } };
type Props = { searchParams: Promise<{ page?: string }> };

export default async function Page({ searchParams }: Props) {
  const page = pageNum((await searchParams).page);
  const [d, boot, popular] = await Promise.all([
    api<{ items: Card[]; has_more: boolean }>(`/latest?page=${page}&per=24&type=live`, { revalidate: 60 }),
    getBootstrap(),
    api<Card[]>("/popular", { revalidate: 300 }),
  ]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "লাইভ" }]} />
      <PageTitle title="লাইভ" sub="চলমান ঘটনার মুহূর্তে মুহূর্তে আপডেট।" />
      <ListingLayout items={d.items} base="/live" page={page} hasMore={d.has_more} boot={boot} popular={popular} />
    </div>
  );
}
