import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, PageTitle, pageNum } from "@/components/Listing";

type Data = { name: string; parent: { name: string; slug: string; level: string } | null; items: Card[]; has_more: boolean };
type Props = { params: Promise<{ slug: string }>; searchParams: Promise<{ page?: string }> };
const load = (slug: string, page: number) => api<Data>(`/locations/division/${encodeURIComponent(slug)}?page=${page}`, { revalidate: 120 });

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const d = await load(slug, 1);
  return { title: `${d.name} বিভাগর খবর`, description: `${d.name} বিভাগর সর্বশেষ সব খবর।`, alternates: { canonical: `/division/${slug}` } };
}

export default async function Page({ params, searchParams }: Props) {
  const { slug } = await params;
  const page = pageNum((await searchParams).page);
  const [d, boot, popular] = await Promise.all([load(slug, page), getBootstrap(), api<Card[]>("/popular")]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "সারা দেশ", href: "/my-district" }, ...(d.parent ? [{ name: d.parent.name, href: `/${d.parent.level}/${d.parent.slug}` }] : []), { name: d.name }]} />
      <PageTitle title={`${d.name} বিভাগ`} sub={`${d.name} বিভাগর সর্বশেষ সব খবর।`} />
      <ListingLayout items={d.items} base={`/division/${slug}`} page={page} hasMore={d.has_more} boot={boot} popular={popular} empty="এই এলাকার কোনো খবর এখনো নেই।" />
    </div>
  );
}
