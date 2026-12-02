import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListRow, PageTitle } from "@/components/Listing";

export const metadata: Metadata = { title: "লাইভ টিভি", description: "সরাসরি সম্প্রচার দেখুন।", alternates: { canonical: "/live-tv" } };

function embed(u: string) {
  const m = u.match(/(?:v=|youtu\.be\/|embed\/|live\/)([\w-]{11})/);
  if (m) return `https://www.youtube-nocookie.com/embed/${m[1]}?autoplay=1&mute=1`;
  const c = u.match(/channel\/(UC[\w-]{22})/);
  return c ? `https://www.youtube-nocookie.com/embed/live_stream?channel=${c[1]}&autoplay=1&mute=1` : "";
}

export default async function Page() {
  const [{ settings: s }, live] = await Promise.all([getBootstrap(), api<{ items: Card[] }>("/latest?per=10&type=live", { revalidate: 60 })]);
  const src = s.live_tv_url ? embed(s.live_tv_url) : "";
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "লাইভ টিভি" }]} />
      <PageTitle title="লাইভ টিভি" />
      {src ? (
        <div className="thumb max-w-[960px]" style={{ aspectRatio: "16/9" }}>
          <iframe src={src} title="লাইভ টিভি" allow="autoplay; encrypted-media; picture-in-picture; fullscreen" className="w-full h-full border-0" />
        </div>
      ) : <p className="text-ink2 py-6">এই মুহূর্তে কোনো সরাসরি সম্প্রচার নেই।</p>}
      {live.items.length > 0 && (
        <section className="mt-8 max-w-[960px]">
          <h2 className="h-serif font-bold text-xl border-b-2 border-brand pb-2 mb-2">লাইভ খবর</h2>
          {live.items.map((a) => <ListRow key={a.id} a={a} />)}
        </section>
      )}
    </div>
  );
}
