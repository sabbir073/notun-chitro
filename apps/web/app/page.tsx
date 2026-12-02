import { api, getBootstrap } from "@/lib/api";
import type { Block } from "@/lib/types";
import { HomeBlocks } from "@/components/HomeBlocks";

export const revalidate = 60;

export default async function Home() {
  const [boot, home] = await Promise.all([getBootstrap(), api<{ blocks: Block[] }>("/home", { tags: ["home"], revalidate: 60 })]);
  const s = boot.settings;
  const ld = {
    "@context": "https://schema.org", "@type": "NewsMediaOrganization", name: s.site_name, alternateName: s.site_name_en, url: s.site_url,
    logo: `${s.site_url}/logo.png`, sameAs: [s.facebook_url, s.youtube_url, s.x_url, s.instagram_url].filter(Boolean),
  };
  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(ld) }} />
      <HomeBlocks blocks={home.blocks} boot={boot} />
    </>
  );
}
