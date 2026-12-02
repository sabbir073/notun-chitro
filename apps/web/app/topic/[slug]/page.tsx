import type { Metadata } from "next";
import Link from "next/link";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, PageTitle, pageNum } from "@/components/Listing";
import { articleHref } from "@/components/ui";
import { bnDate } from "@/lib/bn";

type Data = { tag: { id: number; slug: string; name: string; kind: string; intro: string }; items: Card[]; page: number; has_more: boolean };
type Props = { params: Promise<{ slug: string }>; searchParams: Promise<{ page?: string; order?: string }> };
const load = (slug: string, page: number, order: string) => api<Data>(`/tags/${encodeURIComponent(slug)}?page=${page}${order === "asc" ? "&order=asc" : ""}`, { tags: [`tag:${slug}`], revalidate: 120 });

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const d = await load(decodeURIComponent(slug), 1, "");
  return { title: d.tag.name, description: d.tag.intro || `${d.tag.name} নিয়ে সব খবর, বিশ্লেষণ ও ছবি।`, alternates: { canonical: `/topic/${d.tag.slug}` } };
}

export default async function Page({ params, searchParams }: Props) {
  const slug = decodeURIComponent((await params).slug);
  const sp = await searchParams;
  const page = pageNum(sp.page);
  const order = sp.order === "asc" ? "asc" : "";
  const [d, boot, popular] = await Promise.all([load(slug, page, order), getBootstrap(), api<Card[]>("/popular")]);
  const isEvent = d.tag.kind === "event";
  const base = `/topic/${d.tag.slug}${order ? "?order=asc" : ""}`;
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: isEvent ? "ঘটনাপ্রবাহ" : "বিষয়" }, { name: d.tag.name }]} />
      <PageTitle title={d.tag.name} sub={d.tag.intro}>
        {isEvent && (
          <div className="flex gap-2 mt-3 text-sm font-semibold">
            <Link href={`/topic/${d.tag.slug}`} className={`rounded-full px-4 py-1.5 ${!order ? "bg-brand text-white" : "bg-g50 text-brand dark:text-accent"}`}>নতুন থেকে পুরোনো</Link>
            <Link href={`/topic/${d.tag.slug}?order=asc`} className={`rounded-full px-4 py-1.5 ${order ? "bg-brand text-white" : "bg-g50 text-brand dark:text-accent"}`}>শুরু থেকে (টাইমলাইন)</Link>
          </div>
        )}
      </PageTitle>
      {isEvent && order ? (
        <ol className="relative border-l-2 border-brand/40 ml-2 max-w-[820px]">
          {d.items.map((a) => (
            <li key={a.id} className="pl-6 pb-6 relative">
              <span className="absolute -left-[7px] top-1.5 w-3 h-3 rounded-full bg-breaking" />
              <time dateTime={a.published_at} className="text-[13px] font-bold text-breaking">{bnDate(a.published_at, true)}</time>
              <h2 className="h-serif font-semibold text-[19px] leading-[1.4]"><Link href={articleHref(a)} className="hl">{a.headline}</Link></h2>
              {a.summary && <p className="text-ink2 text-[15px] mt-1 clamp-2">{a.summary}</p>}
            </li>
          ))}
        </ol>
      ) : (
        <ListingLayout items={d.items} base={base} page={page} hasMore={d.has_more} boot={boot} popular={popular} empty="এই বিষয়ে এখনো কোনো খবর নেই।" />
      )}
    </div>
  );
}
