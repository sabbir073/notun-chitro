import type { Metadata } from "next";
import { api, getBootstrap } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListingLayout, PageTitle } from "@/components/Listing";

export const metadata: Metadata = { title: "সর্বাধিক পঠিত", description: "গত ৪৮ ঘণ্টায় পাঠকেরা যা সবচেয়ে বেশি পড়েছেন।", alternates: { canonical: "/popular" } };

export default async function Page() {
  const [items, boot] = await Promise.all([api<Card[]>("/popular", { revalidate: 300 }), getBootstrap()]);
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "সর্বাধিক পঠিত" }]} />
      <PageTitle title="সর্বাধিক পঠিত" sub="গত ৪৮ ঘণ্টায় পাঠকেরা যা সবচেয়ে বেশি পড়েছেন।" />
      <ListingLayout items={items} base="/popular" page={1} hasMore={false} boot={boot} />
    </div>
  );
}
