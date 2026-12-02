import type { Metadata } from "next";
import { SavedList } from "@/components/Reader";
import { Crumbs, PageTitle } from "@/components/Listing";

export const metadata: Metadata = { title: "সংরক্ষিত খবর", robots: { index: false } };

export default function Page() {
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "সংরক্ষিত খবর" }]} />
      <PageTitle title="সংরক্ষিত খবর" sub="সংরক্ষিত খবর ইন্টারনেট ছাড়াও এই ডিভাইসে পড়া যাবে।" />
      <SavedList />
    </div>
  );
}
