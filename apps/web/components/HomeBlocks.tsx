import Link from "next/link";
import type { Block, Bootstrap, Card, Widget } from "@/lib/types";
import { imgUrl } from "@/lib/img";
import { bnDate, bnNum } from "@/lib/bn";
import { AdSlot } from "./AdSlot";
import { IconCamera, IconMic, IconPlay } from "./Icons";
import { LatestTabs, MyDistrict, PollBox } from "./Islands";
import { articleHref, Kicker, SectionHeader, StoryBullet, StoryCard, StoryRow, StoryText, Thumb, Time } from "./ui";

const sec = (s?: { slug: string } | null) => (s ? `/${s.slug}` : undefined);

function Lead({ b, boot }: { b: Block; boot: Bootstrap }) {
  const [lead, ...rest] = b.articles || [];
  if (!lead) return null;
  const under = rest.slice(0, 2), side = rest.slice(2, 5);
  return (
    <section className="wrap py-6 md:py-7 grid gap-7 lg:grid-cols-[minmax(0,620fr)_minmax(0,300fr)_minmax(0,300fr)] lg:gap-[30px]">
      <div>
        <article className="flex flex-col gap-2.5">
          <Link href={articleHref(lead)}><Thumb img={lead.image} w={620} h={349} alt={lead.headline} priority sizes="(max-width:1024px) 100vw, 620px" /></Link>
          <div className="flex items-center gap-2 text-[13px] font-bold">
            <span className="text-breaking">{lead.kicker || lead.section?.name}</span>
            {lead.event && <><span className="text-ink3">·</span><Link href={`/topic/${lead.event.slug}`} className="text-accent">ঘটনাপ্রবাহ: {lead.event.name}</Link></>}
          </div>
          <h1 className="h-serif font-bold text-[28px] md:text-[40px] leading-[1.3]"><Link href={articleHref(lead)} className="hl">{lead.headline}</Link></h1>
          {lead.summary && <p className="text-ink2 text-base md:text-[17px]">{lead.summary}</p>}
          <div className="text-[13px] text-ink3 flex flex-wrap gap-x-2">{lead.byline && <><span>{lead.byline}</span><span>·</span></>}<Time iso={lead.published_at} /></div>
        </article>
        <div className="grid grid-cols-2 gap-5 md:gap-7 mt-4 pt-4 border-t border-rule">
          {under.map((a) => <StoryCard key={a.id} a={a} w={296} h={167} />)}
        </div>
      </div>
      <div className="grid grid-cols-2 lg:grid-cols-1 gap-5 lg:gap-6 content-start">
        {side.map((a) => <StoryCard key={a.id} a={a} w={300} h={169} />)}
      </div>
      <aside className="flex flex-col gap-5">
        <LatestTabs latest={b.latest || []} popular={b.popular || []} />
        <AdSlot slot="sidebar_top" ads={boot.ads} enabled={boot.settings.ads_enabled} />
      </aside>
    </section>
  );
}

function Brief({ b, boot }: { b: Block; boot: Bootstrap }) {
  const d = b.extra as Widget | undefined;
  if (!boot.settings.ai_daily_brief || !d?.items?.length || d.approved === false) return null;
  return (
    <section className="bg-g50">
      <div className="wrap py-8 grid gap-6 md:grid-cols-[1fr_1.4fr_auto] items-center">
        <div>
          <div className="text-[13px] font-bold text-breaking mb-2">✦ {b.title || "আজকের ব্রিফ"}{d.edition ? ` · ${d.edition}` : ""}</div>
          <h2 className="h-serif font-bold text-2xl md:text-[28px] leading-[1.35] text-brand dark:text-accent">{d.title as string}</h2>
          {d.note && <p className="text-[13px] text-ink3 mt-2">{d.note as string}</p>}
        </div>
        <ul className="flex flex-col gap-2.5">
          {d.items.map((t, i) => <li key={i} className="flex gap-3 items-baseline font-semibold"><span className="w-1.5 h-1.5 rounded-full bg-accent shrink-0" />{t}</li>)}
        </ul>
        <Link href="/brief" className="bg-brand text-white rounded-full px-6 py-3 font-semibold flex items-center gap-3 justify-self-start"><IconPlay />পুরো ব্রিফ</Link>
      </div>
    </section>
  );
}

function SectionBig({ b }: { b: Block }) {
  const [first, ...rest] = b.articles || [];
  if (!first) return null;
  if (b.layout === "cards_4") {
    return (
      <section className="wrap py-8">
        <SectionHeader title={b.title || b.section?.name || ""} href={sec(b.section)} />
        <div className="grid grid-cols-2 md:grid-cols-4 gap-x-5 gap-y-6">{(b.articles || []).slice(0, 8).map((a) => <StoryCard key={a.id} a={a} kicker={false} />)}</div>
      </section>
    );
  }
  return (
    <section className="wrap py-8">
      <SectionHeader title={b.title || b.section?.name || ""} href={sec(b.section)} />
      <div className="grid gap-7 lg:grid-cols-[minmax(0,630fr)_minmax(0,622fr)]">
        <StoryCard a={first} w={630} h={394} size="l" kicker={false} />
        <div className="grid grid-cols-2 gap-x-5 gap-y-6 content-start">{rest.slice(0, 4).map((a) => <StoryCard key={a.id} a={a} w={300} h={169} kicker={false} />)}</div>
      </div>
    </section>
  );
}

function ColumnBody({ layout, list }: { layout: string; list: Card[] }) {
  const [first, ...rest] = list;
  if (!first) return <p className="text-ink3 text-sm py-6">এই বিভাগে এখনো খবর নেই।</p>;
  switch (layout) {
    case "bullets":
      return <div>{list.map((a) => <StoryBullet key={a.id} a={a} />)}</div>;
    case "thumb_list":
      return <div>{list.slice(0, 4).map((a) => <StoryRow key={a.id} a={a} />)}</div>;
    case "grid_2x2":
      return (
        <div className="grid grid-cols-2 gap-x-3 gap-y-4">
          {list.slice(0, 4).map((a) => (
            <article key={a.id} className="flex flex-col gap-1.5">
              <Link href={articleHref(a)}><Thumb img={a.image} w={240} h={150} alt={a.headline} sizes="150px" /></Link>
              <h3 className="h-serif text-[15px] font-semibold leading-[1.4]"><Link href={articleHref(a)} className="hl">{a.headline}</Link></h3>
            </article>
          ))}
        </div>
      );
    case "lead_bullets":
      return (<><StoryCard a={first} w={400} h={225} kicker={false} /><div className="mt-2">{rest.slice(0, 3).map((a) => <StoryBullet key={a.id} a={a} />)}</div></>);
    case "lead_thumbs":
      return (
        <div className="grid gap-5 sm:grid-cols-2">
          <StoryCard a={first} w={400} h={250} kicker={false} />
          <div>{rest.slice(0, 3).map((a) => <StoryRow key={a.id} a={a} />)}</div>
        </div>
      );
    default: // lead_list
      return (<><StoryCard a={first} w={400} h={170} kicker={false} /><div className="mt-1">{rest.slice(0, 3).map((a) => <StoryText key={a.id} a={a} />)}</div></>);
  }
}

function Columns({ b }: { b: Block }) {
  const cols = (b.columns || []).filter((c) => c.section);
  if (!cols.length) return null;
  const grid = { 1: "", 2: "lg:grid-cols-2", 3: "md:grid-cols-3", 4: "sm:grid-cols-2 lg:grid-cols-4" }[Math.min(cols.length, 4)];
  return (
    <section className="wrap py-8">
      <div className={`grid gap-x-7 gap-y-10 ${grid}`}>
        {cols.map((c, i) => (
          <div key={i} className={cols.length === 2 && i === 0 ? "lg:border-r lg:border-rule lg:pr-7" : ""}>
            <SectionHeader title={c.section!.name} href={`/${c.section!.slug}`} more="আরও ›" />
            <ColumnBody layout={c.layout || b.layout} list={c.articles || []} />
          </div>
        ))}
      </div>
    </section>
  );
}

function WidgetCard({ title, sub, w, hot }: { title: string; sub?: string; w?: Widget | null; hot?: string }) {
  if (!w?.rows?.length) return null;
  return (
    <div className="bg-surface border border-rule rounded-md p-4">
      <div className="flex justify-between items-baseline border-b border-rule pb-2.5 mb-1">
        <h3 className="font-bold text-brand dark:text-accent">{title}</h3>
        <span className="text-[13px] text-ink3">{sub}</span>
      </div>
      <ul>
        {w.rows.slice(0, 6).map((r, i) => (
          <li key={i} className={`flex justify-between gap-3 py-[7px] text-[15px] ${r.live || r.key === hot ? "text-breaking font-bold" : ""}`}>
            <span>{r.label}</span><span className={i === 0 ? "font-bold" : ""}>{r.value}</span>
          </li>
        ))}
      </ul>
      {w.note && <div className="text-[13px] text-breaking font-semibold mt-1 flex items-center gap-2"><span className="live-dot" />{w.note}</div>}
    </div>
  );
}

function Widgets({ boot }: { boot: Bootstrap }) {
  const s = boot.settings, w = boot.widgets;
  const cards = [
    s.w_prayer && <WidgetCard key="p" title="নামাজের সময়সূচি" sub={s.default_weather_city} w={w.prayer ? { ...w.prayer, rows: w.prayer.rows?.filter((r) => r.key !== "sunrise") } : null} />,
    s.w_gold && <WidgetCard key="g" title="স্বর্ণের দাম" sub={w.gold?.unit} w={w.gold} />,
    s.w_currency && <WidgetCard key="c" title="মুদ্রা বিনিময় হার" sub={w.currency?.unit || "টাকায়"} w={w.currency} />,
    s.w_weather && <WidgetCard key="w" title="আবহাওয়া" sub="আজ" w={w.weather} />,
    s.w_scores && <WidgetCard key="s" title="লাইভ স্কোর" sub={w.scores?.title} w={w.scores} />,
    s.w_dse && <WidgetCard key="d" title="শেয়ারবাজার" sub="ডিএসই" w={w.dse} />,
    s.w_horoscope && <WidgetCard key="h" title="রাশিফল" sub="আজ" w={w.horoscope} />,
  ].filter(Boolean);
  if (!cards.length) return null;
  return (
    <section className="bg-paper">
      <div className="wrap py-8 grid gap-4 grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 items-start">{cards}</div>
    </section>
  );
}

function Overlay({ a, w, h, big = false }: { a: Card; w: number; h: number; big?: boolean }) {
  return (
    <Link href={articleHref(a)} className="relative block rounded overflow-hidden h-full min-h-[160px]">
      <span className="absolute inset-0 bg-rule">{a.image && <img src={imgUrl(a.image, w, h)} alt="" loading="lazy" className="w-full h-full object-cover" />}</span>
      <span className="absolute inset-0 bg-gradient-to-t from-[#0b4f27] via-[#0b4f27]/30 to-transparent" />
      <span className="absolute left-3 right-3 bottom-3 md:left-4 md:bottom-4 text-white flex flex-col gap-2 items-start">
        <span className="bg-breaking text-xs font-bold rounded px-2 py-0.5 flex items-center gap-1.5"><IconCamera width={13} height={13} />{bnNum(a.media_count || 1)}টি ছবি</span>
        <span className={`h-serif font-semibold ${big ? "text-xl md:text-[26px] leading-[1.35]" : "text-base leading-[1.4]"}`}>{a.headline}</span>
      </span>
    </Link>
  );
}

function PhotoGallery({ b }: { b: Block }) {
  const [first, ...rest] = b.articles || [];
  if (!first) return null;
  return (
    <section className="wrap py-8">
      <SectionHeader title={b.title || "ফটো গ্যালারি"} href="/photo" more="সব ছবি ›" />
      <div className="grid gap-5 lg:grid-cols-2">
        <div className="aspect-[3/2]"><Overlay a={first} w={630} h={420} big /></div>
        <div className="grid grid-cols-2 gap-5">{rest.slice(0, 4).map((a) => <div key={a.id} className="aspect-[3/2]"><Overlay a={a} w={305} h={200} /></div>)}</div>
      </div>
    </section>
  );
}

function PlayBadge({ big = false }: { big?: boolean }) {
  return <span className={`absolute inset-0 m-auto ${big ? "w-16 h-16" : "w-11 h-11"} rounded-full bg-breaking text-white flex items-center justify-center`}><IconPlay width={big ? 26 : 18} height={big ? 26 : 18} /></span>;
}

function Video({ b }: { b: Block }) {
  const [first, ...rest] = b.articles || [];
  if (!first) return null;
  const shorts = b.shorts || [];
  return (
    <section className="bg-brand text-white">
      <div className="wrap py-9">
        <SectionHeader title={b.title || "ভিডিও গ্যালারি"} href="/video" more="সব ভিডিও ›" light />
        <div className={`grid gap-7 ${shorts.length ? "lg:grid-cols-2" : ""}`}>
          <article>
            <Link href={articleHref(first)} className="relative block"><Thumb img={first.image} w={620} h={349} alt={first.headline} /><PlayBadge big /></Link>
            <h3 className="h-serif font-semibold text-xl md:text-[21px] leading-[1.4] mt-3"><Link href={articleHref(first)}>{first.headline}</Link></h3>
            <Time iso={first.published_at} className="!text-white/70" />
          </article>
          {shorts.length > 0 && (
            <div>
              <div className="text-sm mb-3"><b>শর্টস</b> <span className="text-white/70">এক মিনিটের খবর</span></div>
              <div className="grid grid-cols-4 gap-3">
                {shorts.map((a) => (
                  <Link key={a.id} href={`/shorts/${a.id}`} className="block">
                    <Thumb img={a.image} w={150} h={266} alt={a.headline} />
                    <span className="block text-sm font-semibold mt-2 clamp-2">{a.headline}</span>
                  </Link>
                ))}
              </div>
            </div>
          )}
        </div>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-5 mt-7 pt-7 border-t border-white/15">
          {rest.slice(0, 4).map((a) => (
            <article key={a.id}>
              <Link href={articleHref(a)} className="relative block"><Thumb img={a.image} w={300} h={169} alt={a.headline} /><PlayBadge /></Link>
              <h3 className="h-serif font-semibold leading-[1.45] mt-2"><Link href={articleHref(a)}>{a.headline}</Link></h3>
              <Time iso={a.published_at} className="!text-white/70" />
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}

function Opinion({ b }: { b: Block }) {
  if (!b.articles?.length) return null;
  return (
    <section className="wrap py-8">
      <SectionHeader title={b.title || "মতামত"} href={sec(b.section) || "/opinion"} more="সব মতামত ›" />
      <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
        {b.articles.map((a) => (
          <article key={a.id} className="bg-g50 rounded-md p-5">
            <div className="flex items-center gap-3 mb-3">
              <span className="w-10 h-10 rounded-full overflow-hidden bg-g100 shrink-0">{a.image && <img src={imgUrl(a.image, 80, 80)} alt="" width={40} height={40} loading="lazy" className="w-full h-full object-cover" />}</span>
              <span className="text-sm font-bold text-accent">{a.byline || "সম্পাদকীয়"}</span>
            </div>
            <h3 className="h-serif text-[19px] font-semibold leading-[1.45]"><Link href={articleHref(a)} className="hl">“{a.headline}”</Link></h3>
          </article>
        ))}
      </div>
    </section>
  );
}

function Trio({ b, boot }: { b: Block; boot: Bootstrap }) {
  const ev = b.extra?.event, poll = b.extra?.poll, pods = b.latest || [];
  const s = boot.settings;
  const cards = [
    s.f_timeline && ev && b.articles?.length ? (
      <div key="t" className="bg-surface border border-rule rounded-md p-5">
        <div className="text-[13px] font-bold text-breaking mb-2">ঘটনাপ্রবাহ</div>
        <h3 className="h-serif text-xl font-bold text-brand dark:text-accent mb-3"><Link href={`/topic/${ev.slug}`}>{ev.name}</Link></h3>
        <ol className="border-l-2 border-rule ml-1.5">
          {b.articles.map((a, i) => (
            <li key={a.id} className="relative pl-5 pb-3.5 last:pb-0">
              <span className={`absolute -left-[6px] top-1.5 w-2.5 h-2.5 rounded-full ${i === 0 ? "bg-breaking" : "bg-accent"}`} />
              <Time iso={a.published_at} className="block" />
              <Link href={articleHref(a)} className="font-semibold hl h-serif">{a.headline}</Link>
            </li>
          ))}
        </ol>
      </div>
    ) : null,
    pods.length ? (
      <div key="p" className="bg-brand text-white rounded-md p-5">
        <div className="text-[13px] font-bold mb-2 flex items-center gap-2"><IconMic width={15} height={15} />পডকাস্ট</div>
        <h3 className="h-serif text-xl font-semibold leading-[1.4]"><Link href={articleHref(pods[0])}>{pods[0].headline}</Link></h3>
        <Link href={articleHref(pods[0])} className="flex items-center gap-4 my-4" aria-label={"শুনুন: " + pods[0].headline}><span className="w-11 h-11 rounded-full bg-breaking flex items-center justify-center"><IconPlay /></span><span className="flex-1 h-1 bg-white/25 rounded"><span className="block w-1/3 h-full bg-white rounded" /></span></Link>
        <ul>{pods.slice(1).map((a) => <li key={a.id} className="border-t border-white/15 py-3 text-[15px]"><Link href={articleHref(a)}>{a.headline}</Link></li>)}</ul>
      </div>
    ) : null,
    s.f_polls && poll ? <div key="v" className="bg-surface border border-rule rounded-md p-5"><PollBox poll={poll} /></div> : null,
  ].filter(Boolean);
  if (!cards.length) return null;
  return (
    <section className="bg-paper">
      <div className={`wrap py-8 grid gap-6 items-start ${cards.length >= 3 ? "lg:grid-cols-3" : cards.length === 2 ? "md:grid-cols-2" : ""}`}>{cards}</div>
    </section>
  );
}

/** One renderer per block type. Order, titles and content come from CMS → হোমপেজ ম্যানেজার. */
export function HomeBlocks({ blocks, boot }: { blocks: Block[]; boot: Bootstrap }) {
  const s = boot.settings;
  return (
    <>
      {blocks.map((b) => {
        switch (b.type) {
          case "lead": return <Lead key={b.id} b={b} boot={boot} />;
          case "brief": return <Brief key={b.id} b={b} boot={boot} />;
          case "ad": return s.ads_enabled ? <div key={b.id} className="wrap py-6"><AdSlot slot={b.config.slot || "home_leaderboard"} ads={boot.ads} enabled /></div> : null;
          case "district": return s.f_my_district ? <section key={b.id} className="wrap py-8"><MyDistrict /></section> : null;
          case "section": return <SectionBig key={b.id} b={b} />;
          case "section_columns": return <Columns key={b.id} b={b} />;
          case "widgets": return <Widgets key={b.id} boot={boot} />;
          case "photo_gallery": return <PhotoGallery key={b.id} b={b} />;
          case "video": return <Video key={b.id} b={b} />;
          case "opinion": return <Opinion key={b.id} b={b} />;
          case "trio": return <Trio key={b.id} b={b} boot={boot} />;
          case "html": return <section key={b.id} className="wrap py-6" dangerouslySetInnerHTML={{ __html: b.config.html || "" }} />;
          default: return null;
        }
      })}
    </>
  );
}
