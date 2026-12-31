import type { Metadata } from "next";
import Link from "next/link";
import { permanentRedirect } from "next/navigation";
import { api, getBootstrap } from "@/lib/api";
import type { Card, SectionRef } from "@/lib/types";
import { AdSlot } from "@/components/AdSlot";
import { bnNum } from "@/lib/bn";
import { imgUrl } from "@/lib/img";
import { articleHref, Pager, SectionHeader, StoryCard, StoryRow, StoryText } from "@/components/ui";

type Data = { section: SectionRef & { description: string; seo_title: string; seo_desc: string }; parent: SectionRef | null; children: SectionRef[]; items: Card[]; page: number; has_more: boolean; popular: Card[] };
type Props = { params: Promise<{ section: string }>; searchParams: Promise<{ page?: string }> };

const load = (slug: string, page: number) => api<Data>(`/sections/${encodeURIComponent(slug)}?page=${page}`, { tags: [`section:${slug}`], revalidate: 120 });

/** Stories of the old WordPress site lived at /old-slug; send them to their new address. */
async function redirectOldStory(section: string) {
  const boot = await getBootstrap();
  if (boot.sections.some((x) => x.slug === section)) return;
  let slug = section;
  try { slug = decodeURIComponent(section); } catch {}
  const old = await api<{ path: string } | null>(`/legacy?slug=${encodeURIComponent(slug)}`, { revalidate: 3600, allow404: true });
  if (old) permanentRedirect(old.path);
}

export async function generateMetadata({ params, searchParams }: Props): Promise<Metadata> {
  const { section } = await params;
  await redirectOldStory(section);
  const page = Math.max(1, parseInt((await searchParams).page || "1") || 1);
  const d = await load(section, page);
  return { title: (d.section.seo_title || d.section.name) + (page > 1 ? ` · পাতা ${bnNum(page)}` : ""), description: d.section.seo_desc || d.section.description, alternates: { canonical: `/${section}` } };
}

export default async function SectionPage({ params, searchParams }: Props) {
  const { section } = await params;
  await redirectOldStory(section);
  const page = Math.max(1, parseInt((await searchParams).page || "1") || 1);
  const [d, boot] = await Promise.all([load(section, page), getBootstrap()]);
  const s = boot.settings;
  const [lead, ...rest] = d.items;
  const top = page === 1 ? rest.slice(0, 4) : [];
  const list = page === 1 ? rest.slice(4) : d.items;
  return (
    <div className="wrap py-6">
      <nav className="text-[13px] text-ink3 mb-2"><Link href="/" className="hl">হোম</Link>{d.parent && <> › <Link href={`/${d.parent.slug}`} className="hl">{d.parent.name}</Link></>} › <span className="text-accent font-semibold">{d.section.name}</span></nav>
      <div className="border-b-2 border-brand pb-3 mb-6">
        <h1 className="h-serif font-bold text-[30px] md:text-[36px] text-brand dark:text-accent leading-tight">{d.section.name}</h1>
        {d.children.length > 0 && (
          <ul className="flex gap-2 mt-3 overflow-x-auto no-scrollbar whitespace-nowrap">
            {d.children.map((c) => <li key={c.id}><Link href={`/${c.slug}`} className="bg-g50 text-brand dark:text-accent text-sm font-semibold rounded-full px-4 py-1.5 block">{c.name}</Link></li>)}
          </ul>
        )}
      </div>
      {!d.items.length && <p className="text-ink3 py-16 text-center">এই বিভাগে এখনো কোনো খবর নেই।</p>}
      {page === 1 && lead && (
        <div className="grid gap-7 lg:grid-cols-[630px_1fr] mb-8">
          <StoryCard a={lead} w={630} h={394} size="l" kicker={false} summary priority />
          <div className="grid grid-cols-2 gap-x-5 gap-y-6 content-start">{top.map((a) => <StoryCard key={a.id} a={a} w={300} h={169} kicker={false} />)}</div>
        </div>
      )}
      <div className="my-6"><AdSlot slot="section_top" ads={boot.ads} enabled={s.ads_enabled} /></div>
      <div className="grid gap-10 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div>
          {list.length > 0 && <SectionHeader title={`${d.section.name}: আরও খবর`} />}
          <div className="flex flex-col">
            {list.map((a) => (
              <article key={a.id} className="grid grid-cols-[120px_1fr] md:grid-cols-[240px_1fr] gap-4 md:gap-5 py-4 border-b border-rule">
                <Link href={articleHref(a)} aria-hidden tabIndex={-1}><span className="thumb" style={{ aspectRatio: "16/10" }}>{a.image && <img src={imgUrl(a.image, 480, 300)} alt="" loading="lazy" width={480} height={300} />}</span></Link>
                <div className="min-w-0">
                  <h2 className="h-serif font-semibold text-[17px] md:text-[21px] leading-[1.4]"><Link href={articleHref(a)} className="hl">{a.headline}</Link></h2>
                  {a.summary && <p className="hidden md:block text-ink2 text-[15px] mt-1.5 clamp-2">{a.summary}</p>}
                  <time dateTime={a.published_at} data-rel className="text-[13px] text-ink3 block mt-1.5" />
                </div>
              </article>
            ))}
          </div>
          <Pager base={`/${section}`} page={page} hasMore={d.has_more} />
        </div>
        <aside className="flex flex-col gap-7">
          <AdSlot slot="sidebar_top" ads={boot.ads} enabled={s.ads_enabled} />
          {d.popular.length > 0 && (
            <div>
              <SectionHeader title={`${d.section.name}: সর্বাধিক পঠিত`} />
              {d.popular.map((c) => <StoryText key={c.id} a={c} time={false} />)}
            </div>
          )}
        </aside>
      </div>
    </div>
  );
}
