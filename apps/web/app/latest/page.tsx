import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, MediaGrid, PageTitle, pageNum } from "@/components/Listing";
import { Pager } from "@/components/ui";

export const metadata: Metadata = { title: "সর্বশেষ খবর", description: "এই মুহূর্তের সব খবর, সময়ের ক্রমে।", alternates: { canonical: "/latest" } };
type Props = { searchParams: Promise<{ page?: string }> };

export default async function Page({ searchParams }: Props) {
  const page = pageNum((await searchParams).page);
  const [d, boot, popular] = await Promise.all([
    api<{ items: Card[]; has_more: boolean }>(`/latest?page=${page}&per=24`, { revalidate: 60 }),
    getBootstrap(),
    api<Card[]>("/popular", { revalidate: 300 }),
  ]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "সর্বশেষ খবর" }]} />
      <PageTitle title="সর্বশেষ খবর" sub="এই মুহূর্তের সব খবর, সময়ের ক্রমে।" />
      <ListingLayout items={d.items} base="/latest" page={page} hasMore={d.has_more} boot={boot} popular={popular} />
    </div>
  );
}
