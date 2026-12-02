import type { Metadata } from "next";
import { ForYouList } from "@/components/Reader";
import { Crumbs, PageTitle } from "@/components/Listing";

export const metadata: Metadata = { title: "আপনার জন্য", robots: { index: false } };

export default function Page() {
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "আপনার জন্য" }]} />
      <PageTitle title="আপনার জন্য" sub="আপনার পছন্দের বিষয়, জেলা ও পড়ার অভ্যাস অনুযায়ী বাছাই করা খবর।" />
      <ForYouList />
    </div>
  );
}
