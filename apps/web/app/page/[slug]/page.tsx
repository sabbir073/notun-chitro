import type { Metadata } from "next";
import { api } from "@/lib/api";
import { Crumbs, PageTitle } from "@/components/Listing";
import { bnDate } from "@/lib/bn";

type P = { slug: string; title: string; body_html: string; seo_desc: string; updated_at: string };
type Props = { params: Promise<{ slug: string }> };
const load = (slug: string) => api<P>(`/pages/${encodeURIComponent(slug)}`, { tags: [`page:${slug}`], revalidate: 600 });

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const p = await load((await params).slug);
  return { title: p.title, description: p.seo_desc || undefined, alternates: { canonical: `/page/${p.slug}` } };
}

export default async function Page({ params }: Props) {
  const p = await load((await params).slug);
  return (
    <div className="wrap py-6">
      <div className="max-w-[780px] mx-auto">
        <Crumbs items={[{ name: p.title }]} />
        <PageTitle title={p.title} />
        {/* body_html is sanitised by the API (bluemonday) when the page is saved */}
        <div className="prose-bn" dangerouslySetInnerHTML={{ __html: p.body_html }} />
        <p className="text-[13px] text-ink3 mt-8">সর্বশেষ হালনাগাদ: {bnDate(p.updated_at)}</p>
      </div>
    </div>
  );
}
