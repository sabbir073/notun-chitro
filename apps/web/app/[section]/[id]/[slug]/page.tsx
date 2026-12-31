import type { Metadata } from "next";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { api, getBootstrap } from "@/lib/api";
import type { Card, Img, SectionRef } from "@/lib/types";
import { bnDate, bnNum } from "@/lib/bn";
import { imgUrl, mediaUrl, ogImage } from "@/lib/img";
import { AdSlot } from "@/components/AdSlot";
import { articleHref, SectionHeader, StoryCard, StoryText, Thumb, Time } from "@/components/ui";
import { Comments, FontSize, LiveUpdates, ReadingProgress, ShareBar } from "@/components/ArticleIslands";
import { ArticleBeacon, AskBox, ListenButton, PhotocardButton, SaveButton } from "@/components/Reader";

type Article = {
  id: number; slug: string; type: string; kicker: string; headline: string; subheadline: string; summary: string; body_html: string;
  seo_title: string; seo_desc: string; social_title: string; byline: string; dateline: string; video_url: string; audio_key: string; audio_title: string;
  is_sponsored: boolean; comments_enabled: boolean; report_type: string; transparency: Record<string, any>; reading_minutes: number;
  published_at: string; first_published_at: string; updated_at: string; section: SectionRef | null; featured_image: Img | null; gallery: Img[];
  tags: { id: number; slug: string; name: string; kind: string }[];
  locations: { district_name?: string; district_slug?: string; upazila_name?: string }[];
};
type Data = {
  article: Article; corrections: { note: string; created_at: string }[]; related: Card[]; event: { slug: string; name: string } | null;
  timeline: Card[] | null; next: Card | null; latest: Card[]; popular: Card[]; comment_count: number;
};
type Props = { params: Promise<{ section: string; id: string; slug: string }> };

const load = (id: string) => api<Data>(`/articles/${id}`, { tags: [`article:${id}`], revalidate: 300 });

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { id } = await params;
  if (!/^\d+$/.test(id)) return {};
  const [{ article: a }, boot] = await Promise.all([load(id), getBootstrap()]);
  const site = boot.settings.site_url || "";
  const url = `${site}${articleHref(a)}`;
  const image = a.featured_image ? `${site}${imgUrl(a.featured_image, 1200, 630)}` : undefined;
  const desc = a.seo_desc || a.summary;
  return {
    title: a.seo_title || a.headline,
    description: desc,
    alternates: { canonical: url },
    openGraph: { type: "article", url, title: a.social_title || a.headline, description: desc, images: [image ? { url: image, width: 1200, height: 630 } : ogImage(boot.settings)], publishedTime: a.published_at, modifiedTime: a.updated_at, section: a.section?.name },
    twitter: { card: "summary_large_image", title: a.social_title || a.headline, description: desc, images: [image || ogImage(boot.settings).url] },
  };
}

function youtubeId(u: string) {
  const m = u.match(/(?:v=|youtu\.be\/|embed\/|shorts\/)([\w-]{11})/);
  return m ? m[1] : "";
}

/** Inserts in-article ad placeholders after the 3rd and 8th paragraph. */
function splitBody(html: string) {
  const parts = html.split(/(?<=<\/p>)/);
  if (parts.length < 6) return [html];
  const a = parts.slice(0, 3).join(""), b = parts.slice(3, 8).join(""), c = parts.slice(8).join("");
  return c ? [a, b, c] : [a, b];
}

export default async function ArticlePage({ params }: Props) {
  const { section, id, slug } = await params;
  if (!/^\d+$/.test(id)) notFound();
  const [d, boot] = await Promise.all([load(id), getBootstrap()]);
  const a = d.article, s = boot.settings;
  // The id is authoritative: old or edited slugs and moved sections redirect permanently.
  const canonical = articleHref(a);
  if (decodeURIComponent(slug) !== a.slug || section !== (a.section?.slug || "news")) permanentRedirect(canonical);

  const live = a.type === "live" ? await api<any[]>(`/articles/${id}/live`, { tags: [`article:${id}`], revalidate: 30 }) : [];
  const site = s.site_url || "";
  const yt = a.video_url ? youtubeId(a.video_url) : "";
  const body = splitBody(a.body_html);
  const desc = a.seo_desc || a.summary;
  const updated = new Date(a.updated_at).getTime() - new Date(a.published_at).getTime() > 120000;
  const ld = [
    {
      "@context": "https://schema.org", "@type": a.type === "opinion" ? "OpinionNewsArticle" : a.type === "live" ? "LiveBlogPosting" : "NewsArticle",
      headline: a.headline, description: desc, datePublished: a.published_at, dateModified: a.updated_at, mainEntityOfPage: `${site}${canonical}`,
      image: a.featured_image ? [`${site}${imgUrl(a.featured_image, 1200, 675)}`, `${site}${imgUrl(a.featured_image, 1200, 900)}`, `${site}${imgUrl(a.featured_image, 1200, 1200)}`] : undefined,
      articleSection: a.section?.name, inLanguage: "bn",
      author: { "@type": "Organization", name: a.byline || s.site_name },
      publisher: { "@type": "NewsMediaOrganization", name: s.site_name, logo: { "@type": "ImageObject", url: `${site}/logo.png` } },
    },
    {
      "@context": "https://schema.org", "@type": "BreadcrumbList",
      itemListElement: [{ "@type": "ListItem", position: 1, name: "হোম", item: site + "/" }, a.section && { "@type": "ListItem", position: 2, name: a.section.name, item: `${site}/${a.section.slug}` }].filter(Boolean),
    },
  ];
  const tr = a.transparency || {};
  const context: string[] = Array.isArray(tr.context) ? tr.context.filter((c: unknown) => typeof c === "string" && c.trim()) : [];

  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(ld) }} />
      {s.f_reading_progress && <ReadingProgress />}
      <ArticleBeacon id={a.id} sectionId={a.section?.id} />
      <div className="wrap py-5 grid gap-10 lg:grid-cols-[minmax(0,800px)_300px] lg:justify-between">
        <article className="min-w-0">
          <nav className="text-[13px] text-ink3 mb-3" aria-label="ব্রেডক্রাম্ব">
            <Link href="/" className="hl">হোম</Link>{a.section && <> › <Link href={`/${a.section.slug}`} className="text-accent font-semibold">{a.section.name}</Link></>}
          </nav>
          <div className="flex flex-wrap items-center gap-2 text-[13px] font-bold mb-2">
            <span className="text-breaking">{a.kicker || a.section?.name}</span>
            {d.event && <Link href={`/topic/${d.event.slug}`} className="bg-g50 text-accent rounded-full px-3 py-0.5">ঘটনাপ্রবাহ: {d.event.name} ›</Link>}
            {a.is_sponsored && <span className="bg-paper border border-rule rounded px-2 py-0.5 text-ink2">{s.sponsored_label}</span>}
          </div>
          <h1 className="h-serif font-extrabold text-[28px] md:text-[40px] leading-[1.32]">{a.headline}</h1>
          {a.subheadline && <p className="h-serif text-xl text-ink2 mt-2">{a.subheadline}</p>}
          {a.summary && <p className="text-lg text-ink2 mt-3">{a.summary}</p>}

          <div className="flex flex-wrap items-center justify-between gap-3 border-y border-rule py-3 my-5">
            <div className="text-[13px]">
              <div className="font-bold text-sm">{a.byline || s.site_name}</div>
              <div className="text-ink3">
                প্রকাশ: {bnDate(a.published_at, true)}
                {updated && <> · হালনাগাদ: {bnDate(a.updated_at, true)}</>} · {bnNum(a.reading_minutes)} মিনিটে পড়ুন
              </div>
            </div>
            <div className="flex items-center gap-2"><ShareBar title={a.headline} compact /><FontSize /></div>
          </div>

          {yt ? (
            <div className="thumb" style={{ aspectRatio: "16/9" }}>
              <iframe src={`https://www.youtube-nocookie.com/embed/${yt}`} title={a.headline} loading="lazy" allow="accelerometer; encrypted-media; picture-in-picture; fullscreen" className="w-full h-full border-0" />
            </div>
          ) : a.featured_image && (
            <figure>
              <Thumb img={a.featured_image} w={800} h={450} alt={a.headline} priority sizes="(max-width:1024px) 100vw, 800px" />
              <figcaption className="text-[13px] text-ink3 mt-2">{a.featured_image.caption}{a.featured_image.credit && <> · ছবি: {a.featured_image.credit}</>}</figcaption>
            </figure>
          )}

          {a.audio_key && (
            <div className="border border-rule rounded-md p-4 my-5 bg-g50">
              <div className="text-[13px] font-bold text-accent mb-2">🎧 {a.type === "podcast" ? "পডকাস্ট শুনুন" : "অডিও"}{a.audio_title ? `: ${a.audio_title}` : ""}</div>
              <audio src={mediaUrl(a.audio_key)} controls preload="none" className="w-full" />
            </div>
          )}

          <div className="flex flex-wrap items-center gap-2 mt-4">
            <SaveButton id={a.id} offline={!!s.f_offline} />
            {s.ai_tts && a.type !== "podcast" && a.type !== "video" && <ListenButton id={a.id} />}
            {s.f_photocard && (
              <PhotocardButton headline={a.headline} image={a.featured_image ? imgUrl(a.featured_image, 1080, 608) : ""} logo={s.logo_key ? mediaUrl(s.logo_key) : "/logo.png"}
                site={(s.site_url || "").replace(/^https?:\/\//, "")} date={bnDate(a.published_at)} brand={s.color_primary || "#0b4f27"} />
            )}
          </div>

          {s.f_transparency && (a.report_type || tr.sources) && (
            <aside className="border border-rule rounded-md p-4 my-5 text-[13px]" aria-label="এই প্রতিবেদন সম্পর্কে">
              <div className="font-bold text-accent mb-2">ⓘ এই প্রতিবেদন সম্পর্কে</div>
              <dl className="grid grid-cols-2 md:grid-cols-4 gap-3">
                {a.report_type && <div><dt className="text-ink3">প্রতিবেদনের ধরন</dt><dd className="font-semibold">{a.report_type}</dd></div>}
                {tr.sources && <div><dt className="text-ink3">তথ্যের উৎস</dt><dd className="font-semibold">{tr.sources}</dd></div>}
                <div><dt className="text-ink3">প্রথম প্রকাশ</dt><dd className="font-semibold">{bnDate(a.first_published_at || a.published_at, true)}</dd></div>
                <div><dt className="text-ink3">সংশোধন</dt><dd className="font-semibold">{d.corrections.length ? `${bnNum(d.corrections.length)}টি` : "নেই"}</dd></div>
              </dl>
            </aside>
          )}

          {context.length > 0 && (
            <aside className="border-l-4 border-accent bg-g50 rounded-r-md p-4 my-5" aria-label="প্রেক্ষাপট">
              <div className="font-bold text-accent text-[15px] mb-2">প্রেক্ষাপট</div>
              <ul className="list-disc pl-5 flex flex-col gap-1.5 text-[15px]">{context.map((c, i) => <li key={i}>{c}</li>)}</ul>
            </aside>
          )}

          <div id="article-body" className="mt-5">
            {body.map((html, i) => (
              <div key={i}>
                <div className="prose-bn" dangerouslySetInnerHTML={{ __html: html }} />
                {i < body.length - 1 && <div className="my-6"><AdSlot slot={`article_inline_${i + 1}`} ads={boot.ads} enabled={s.ads_enabled && !a.is_sponsored} /></div>}
              </div>
            ))}
          </div>

          {a.gallery.length > 0 && (
            <div className="mt-6 flex flex-col gap-6">
              {a.gallery.map((g, i) => (
                <figure key={g.id}>
                  <img src={imgUrl(g, 800, Math.round((800 * (g.h || 450)) / (g.w || 800)))} width={800} height={Math.round((800 * (g.h || 450)) / (g.w || 800))} alt={g.alt || g.caption || ""} loading="lazy" className="rounded w-full" />
                  <figcaption className="text-[13px] text-ink3 mt-2">{bnNum(i + 1)}/{bnNum(a.gallery.length)} · {g.caption}{g.credit && <> · ছবি: {g.credit}</>}</figcaption>
                </figure>
              ))}
            </div>
          )}

          {a.type === "live" && <LiveUpdates id={a.id} initial={live} />}

          {s.ai_ask_article && a.type !== "video" && a.type !== "photo" && <AskBox id={a.id} />}

          {a.tags.length > 0 && (
            <div className="flex flex-wrap items-center gap-2 mt-7">
              <span className="text-sm font-bold">বিষয়:</span>
              {a.tags.map((t) => <Link key={t.id} href={`/topic/${t.slug}`} className="bg-paper border border-rule rounded-full px-3 py-1 text-[13px] font-semibold hl">{t.name}</Link>)}
              {a.locations.filter((l) => l.district_slug).map((l, i) => <Link key={i} href={`/district/${l.district_slug}`} className="bg-paper border border-rule rounded-full px-3 py-1 text-[13px] font-semibold hl">{l.district_name}</Link>)}
            </div>
          )}

          <div className="text-[13px] text-ink3 mt-5 border-t border-rule pt-4">
            {d.corrections.length > 0 ? (
              <details>
                <summary className="cursor-pointer font-semibold text-ink2">সংশোধনী ইতিহাস ({bnNum(d.corrections.length)})</summary>
                <ul className="mt-2 flex flex-col gap-2">{d.corrections.map((c, i) => <li key={i}><b>{bnDate(c.created_at, true)}:</b> {c.note}</li>)}</ul>
              </details>
            ) : <>সংশোধনী ইতিহাস: এই প্রতিবেদনে কোনো সংশোধনী হয়নি।</>}
            {s.email && <> ভুল চোখে পড়লে জানান: <a href={`mailto:${s.email}`} className="text-accent underline">{s.email}</a></>}
          </div>

          <div className="mt-5"><ShareBar title={a.headline} /></div>

          {s.f_comments && <Comments id={a.id} enabled={a.comments_enabled} count={d.comment_count} mode={s.comments_mode} />}
        </article>

        <aside className="flex flex-col gap-7 min-w-0">
          <AdSlot slot="sidebar_top" ads={boot.ads} enabled={s.ads_enabled} />
          {s.f_timeline && d.event && d.timeline && d.timeline.length > 1 && (
            <div className="border border-rule rounded-md p-4">
              <div className="text-[13px] font-bold text-accent mb-3">ঘটনাপ্রবাহ: {d.event.name}</div>
              <ol className="border-l-2 border-rule ml-1.5">
                {d.timeline.map((t) => (
                  <li key={t.id} className="relative pl-4 pb-3 last:pb-0 text-sm">
                    <span className={`absolute -left-[6px] top-1.5 w-2.5 h-2.5 rounded-full ${t.id === a.id ? "bg-breaking" : "bg-accent"}`} />
                    <Time iso={t.published_at} className="block" />
                    {t.id === a.id ? <b>{t.headline}</b> : <Link href={articleHref(t)} className="hl font-semibold">{t.headline}</Link>}
                  </li>
                ))}
              </ol>
              <Link href={`/topic/${d.event.slug}`} className="block text-sm font-semibold text-breaking mt-3">পুরো ঘটনাপ্রবাহ ›</Link>
            </div>
          )}
          <div>
            <SectionHeader title="সর্বশেষ" href="/latest" more="সব ›" />
            {d.latest.map((c) => <StoryText key={c.id} a={c} />)}
          </div>
          <div>
            <SectionHeader title="সর্বাধিক পঠিত" />
            {d.popular.map((c, i) => (
              <div key={c.id} className="flex gap-3 py-3 border-b border-rule last:border-0">
                <span className="h-serif font-bold text-2xl text-g100 leading-none pt-1">{bnNum(i + 1)}</span>
                <Link href={articleHref(c)} className="h-serif font-semibold hl leading-[1.45]">{c.headline}</Link>
              </div>
            ))}
          </div>
          <div className="lg:sticky lg:top-16"><AdSlot slot="sidebar_sticky" ads={boot.ads} enabled={s.ads_enabled} label="বিজ্ঞাপন" /></div>
        </aside>
      </div>

      {d.related.length > 0 && (
        <section className="wrap py-6">
          <SectionHeader title="আরও পড়ুন" href={a.section ? `/${a.section.slug}` : undefined} more={`${a.section?.name || ""} ›`} />
          <div className="grid grid-cols-2 md:grid-cols-4 gap-x-5 gap-y-6">{d.related.map((c) => <StoryCard key={c.id} a={c} kicker={false} />)}</div>
        </section>
      )}
      {d.next && (
        <div className="wrap">
          <Link href={articleHref(d.next)} className="block bg-g50 rounded-md px-5 py-4"><span className="text-[13px] font-bold text-breaking mr-3">পরের খবর ›</span><span className="h-serif font-semibold text-lg">{d.next.headline}</span></Link>
        </div>
      )}
    </>
  );
}
