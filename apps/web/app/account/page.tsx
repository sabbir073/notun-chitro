import type { Metadata } from "next";
import { getBootstrap } from "@/lib/api";
import { AccountPanel } from "@/components/Reader";
import { Crumbs, PageTitle } from "@/components/Listing";

export const metadata: Metadata = { title: "আমার অ্যাকাউন্ট", robots: { index: false } };

export default async function Page() {
  const b = await getBootstrap();
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "আমার অ্যাকাউন্ট" }]} />
      <PageTitle title="আমার অ্যাকাউন্ট" />
      <AccountPanel sections={b.sections.filter((s) => !s.parent_id).map((s) => ({ id: s.id, slug: s.slug, name: s.name }))} />
    </div>
  );
}
