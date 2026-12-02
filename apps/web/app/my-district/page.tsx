import type { Metadata } from "next";
import Link from "next/link";
import { api } from "@/lib/api";
import { MyDistrict } from "@/components/Islands";
import { Crumbs, PageTitle } from "@/components/Listing";

export const metadata: Metadata = { title: "আমার জেলা", description: "৮ বিভাগ, ৬৪ জেলা ও সব উপজেলার খবর। নিজের জেলা বেছে নিন।", alternates: { canonical: "/my-district" } };
type Loc = { divisions: { id: number; name_bn: string; slug: string }[]; districts: { id: number; division_id: number; name_bn: string; slug: string }[] };

export default async function Page() {
  const loc = await api<Loc>("/locations", { revalidate: 86400 });
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "আমার জেলা" }]} />
      <MyDistrict />
      <div className="mt-10">
        <PageTitle title="সব বিভাগ ও জেলা" />
        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          {loc.divisions.map((dv) => (
            <section key={dv.id}>
              <h2 className="h-serif font-bold text-lg text-brand dark:text-accent border-b border-rule pb-1.5 mb-2"><Link href={`/division/${dv.slug}`} className="hl">{dv.name_bn} বিভাগ</Link></h2>
              <ul className="flex flex-wrap gap-x-3 gap-y-1.5 text-[15px]">
                {loc.districts.filter((d) => d.division_id === dv.id).map((d) => <li key={d.id}><Link href={`/district/${d.slug}`} className="hl">{d.name_bn}</Link></li>)}
              </ul>
            </section>
          ))}
        </div>
      </div>
    </div>
  );
}
