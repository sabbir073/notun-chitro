import Link from "next/link";
import type { Bootstrap, Card } from "@/lib/types";
import { AdSlot } from "@/components/AdSlot";
import { articleHref, Pager, SectionHeader, StoryCard, StoryText, Thumb, Time } from "@/components/ui";
import { IconPlay } from "@/components/Icons";

export const pageNum = (v?: string) => Math.max(1, Math.min(500, parseInt(v || "1") || 1));

export function Crumbs({ items }: { items: { name: string; href?: string }[] }) {
  return (
    <nav className="text-[13px] text-ink3 mb-2" aria-label="ব্রেডক্রাম্ব">
      <Link href="/" className="hl">হোম</Link>
      {items.map((c, i) => (
        <span key={i}> › {c.href ? <Link href={c.href} className="hl">{c.name}</Link> : <span className="text-accent font-semibold">{c.name}</span>}</span>
      ))}
    </nav>
  );
}

export function PageTitle({ title, sub, children }: { title: string; sub?: string; children?: React.ReactNode }) {
  return (
    <div className="border-b-2 border-brand pb-3 mb-6">
      <h1 className="h-serif font-bold text-[30px] md:text-[36px] text-brand dark:text-accent leading-tight">{title}</h1>
      {sub && <p className="text-ink2 mt-1.5 max-w-[780px]">{sub}</p>}
      {children}
    </div>
  );
}

/** One row of the standard news list: thumbnail left, headline + summary right. */
export function ListRow({ a }: { a: Card }) {
  return (
    <article className="grid grid-cols-[120px_1fr] md:grid-cols-[240px_1fr] gap-4 md:gap-5 py-4 border-b border-rule">
      <Link href={articleHref(a)} aria-hidden tabIndex={-1}><Thumb img={a.image} w={480} h={300} alt={a.headline} sizes="(max-width:768px) 120px, 240px" /></Link>
      <div className="min-w-0">
        {a.section && <Link href={`/${a.section.slug}`} className="text-[13px] font-bold text-breaking">{a.section.name}</Link>}
        <h2 className="h-serif font-semibold text-[17px] md:text-[21px] leading-[1.4]"><Link href={articleHref(a)} className="hl">{a.headline}</Link></h2>
        {a.summary && <p className="hidden md:block text-ink2 text-[15px] mt-1.5 clamp-2">{a.summary}</p>}
        <Time iso={a.published_at} className="block mt-1.5" />
      </div>
    </article>
  );
}

/** Standard two-column listing page: list on the left, sidebar (ad + popular) on the right. */
export function ListingLayout({ items, base, page, hasMore, boot, popular, empty = "এখানে এখনো কোনো খবর নেই।", popularTitle = "সর্বাধিক পঠিত" }: { items: Card[]; base: string; page: number; hasMore: boolean; boot: Bootstrap; popular?: Card[]; empty?: string; popularTitle?: string }) {
  return (
    <div className="grid gap-10 lg:grid-cols-[minmax(0,1fr)_300px]">
      <div>
        {!items.length && <p className="text-ink3 py-16 text-center">{empty}</p>}
        <div className="flex flex-col">{items.map((a) => <ListRow key={a.id} a={a} />)}</div>
        <Pager base={base} page={page} hasMore={hasMore} />
      </div>
      <aside className="flex flex-col gap-7">
        <AdSlot slot="sidebar_top" ads={boot.ads} enabled={boot.settings.ads_enabled} />
        {popular && popular.length > 0 && (
          <div>
            <SectionHeader title={popularTitle} />
            {popular.map((c) => <StoryText key={c.id} a={c} time={false} />)}
          </div>
        )}
      </aside>
    </div>
  );
}

/** Grid of image cards, used by video / photo / podcast listings. */
export function MediaGrid({ items, kind }: { items: Card[]; kind: "video" | "photo" | "podcast" }) {
  return (
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-x-5 gap-y-7">
      {items.map((a) => (
        <article key={a.id} className="flex flex-col gap-2 min-w-0">
          <Link href={articleHref(a)} className="relative block" aria-hidden tabIndex={-1}>
            <Thumb img={a.image} w={400} h={kind === "podcast" ? 400 : 225} alt={a.headline} sizes="(max-width:1024px) 50vw, 300px" />
            {kind === "video" && <span className="absolute left-2 bottom-2 w-9 h-9 rounded-full bg-breaking text-white grid place-items-center"><IconPlay width={16} height={16} /></span>}
          </Link>
          <h2 className="h-serif font-semibold text-[16px] md:text-[17px] leading-[1.45]"><Link href={articleHref(a)} className="hl">{a.headline}</Link></h2>
          <Time iso={a.published_at} />
        </article>
      ))}
    </div>
  );
}

export { StoryCard };
