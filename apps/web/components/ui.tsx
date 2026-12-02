import Link from "next/link";
import type { Card, Img } from "@/lib/types";
import { imgUrl } from "@/lib/img";
import { relTime } from "@/lib/bn";

export function articleHref(a: { id: number; slug: string; section?: { slug: string } | null }) {
  return `/${a.section?.slug || "news"}/${a.id}/${a.slug}`;
}

/** Fixed-ratio thumbnail: reserves space (CLS 0), lazy by default. */
export function Thumb({ img, w, h, alt = "", priority = false, className = "", sizes }: { img?: Img | null; w: number; h: number; alt?: string; priority?: boolean; className?: string; sizes?: string }) {
  return (
    <span className={`thumb ${className}`} style={{ aspectRatio: `${w}/${h}` }}>
      {img?.key && (
        <img
          src={imgUrl(img, w, h)}
          srcSet={`${imgUrl(img, Math.round(w / 2), Math.round(h / 2))} ${Math.round(w / 2)}w, ${imgUrl(img, w, h)} ${w}w, ${imgUrl(img, w * 2, h * 2)} ${w * 2}w`}
          sizes={sizes || `(max-width: 768px) 100vw, ${w}px`}
          width={w}
          height={h}
          alt={img.alt || alt}
          loading={priority ? "eager" : "lazy"}
          fetchPriority={priority ? "high" : undefined}
          decoding="async"
        />
      )}
    </span>
  );
}

export function Time({ iso, className = "" }: { iso?: string | null; className?: string }) {
  if (!iso) return null;
  return (
    <time dateTime={iso} data-rel className={`text-[13px] text-ink3 ${className}`} suppressHydrationWarning>
      {relTime(iso)}
    </time>
  );
}

export function Kicker({ a }: { a: Card }) {
  const label = a.kicker || a.section?.name;
  if (!label) return null;
  return <span className="text-[13px] font-bold text-breaking leading-tight">{label}</span>;
}

export function SectionHeader({ title, href, more = "আরও খবর ›", light = false }: { title: string; href?: string; more?: string; light?: boolean }) {
  return (
    <div className={`flex items-end justify-between border-b-2 pb-2 mb-5 ${light ? "border-white/80" : "border-brand"}`}>
      <h2 className={`h-serif font-bold text-[22px] md:text-2xl leading-tight ${light ? "text-white" : "text-brand dark:text-accent"}`}>
        {href ? <Link href={href}>{title}</Link> : title}
      </h2>
      {href && (
        <Link href={href} className={`text-sm font-semibold ${light ? "text-white" : "text-breaking"}`}>
          {more}
        </Link>
      )}
    </div>
  );
}

/** Image on top, kicker, headline, time. */
export function StoryCard({ a, w = 400, h = 225, size = "s", kicker = true, summary = false, priority = false }: { a: Card; w?: number; h?: number; size?: "s" | "m" | "l" | "xl"; kicker?: boolean; summary?: boolean; priority?: boolean }) {
  const cls = { s: "text-[17px] font-semibold leading-[1.45]", m: "text-[21px] font-semibold leading-[1.4]", l: "text-[22px] md:text-[28px] font-bold leading-[1.35]", xl: "text-[26px] md:text-[40px] font-bold leading-[1.3]" }[size];
  return (
    <article className="flex flex-col gap-2 min-w-0">
      <Link href={articleHref(a)} aria-hidden tabIndex={-1}>
        <Thumb img={a.image} w={w} h={h} alt={a.headline} priority={priority} />
      </Link>
      {kicker && <Kicker a={a} />}
      <h3 className={`h-serif ${cls}`}>
        <Link href={articleHref(a)} className="hl">{a.headline}</Link>
      </h3>
      {summary && a.summary && <p className="text-ink2 text-[15px] md:text-base clamp-3">{a.summary}</p>}
      <Time iso={a.published_at} />
    </article>
  );
}

/** Small thumbnail on the left, headline on the right. */
export function StoryRow({ a, thumb = true }: { a: Card; thumb?: boolean }) {
  return (
    <article className="flex gap-3 py-3 border-b border-rule last:border-0 min-w-0">
      {thumb && (
        <Link href={articleHref(a)} className="shrink-0 w-[104px]" aria-hidden tabIndex={-1}>
          <Thumb img={a.image} w={208} h={132} alt={a.headline} sizes="104px" />
        </Link>
      )}
      <div className="min-w-0 flex flex-col gap-1">
        <h3 className="h-serif text-base font-semibold leading-[1.45]">
          <Link href={articleHref(a)} className="hl">{a.headline}</Link>
        </h3>
        <Time iso={a.published_at} />
      </div>
    </article>
  );
}

/** Text only: headline + time, with divider. */
export function StoryText({ a, time = true }: { a: Card; time?: boolean }) {
  return (
    <article className="py-3 border-b border-rule last:border-0">
      <h3 className="h-serif text-base font-semibold leading-[1.45]">
        <Link href={articleHref(a)} className="hl">{a.headline}</Link>
      </h3>
      {time && <Time iso={a.published_at} />}
    </article>
  );
}

export function StoryBullet({ a }: { a: Card }) {
  return (
    <article className="py-[9px] border-b border-rule last:border-0 flex gap-2.5 items-baseline">
      <span className="w-[6px] h-[6px] bg-breaking shrink-0 translate-y-[-2px]" />
      <h3 className="h-serif text-base font-semibold leading-[1.45]">
        <Link href={articleHref(a)} className="hl">{a.headline}</Link>
      </h3>
    </article>
  );
}

export function Pager({ base, page, hasMore }: { base: string; page: number; hasMore: boolean }) {
  const sep = base.includes("?") ? "&" : "?";
  return (
    <nav className="flex justify-center gap-3 mt-8" aria-label="পাতা">
      {page > 1 && (
        <Link href={page === 2 ? base : `${base}${sep}page=${page - 1}`} className="px-5 py-2 border border-brand text-brand dark:text-accent rounded font-semibold text-sm">‹ আগের পাতা</Link>
      )}
      {hasMore && (
        <Link href={`${base}${sep}page=${page + 1}`} className="px-5 py-2 bg-brand text-white rounded font-semibold text-sm">আরও খবর ›</Link>
      )}
    </nav>
  );
}
