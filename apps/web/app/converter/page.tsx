import type { Metadata } from "next";
import { Crumbs, PageTitle } from "@/components/Listing";
import { Converter } from "./Converter";

export const metadata: Metadata = { title: "বিজয় থেকে ইউনিকোড কনভার্টার", description: "বিজয় (SutonnyMJ) লেখা এক ক্লিকে ইউনিকোড বাংলায় রূপান্তর করুন।", alternates: { canonical: "/converter" } };

export default function Page() {
  return (
    <div className="wrap py-6">
      <Crumbs items={[{ name: "কনভার্টার" }]} />
      <PageTitle title="বিজয় থেকে ইউনিকোড কনভার্টার" sub="বিজয় (SutonnyMJ) ফন্টে লেখা টেক্সট বাঁ পাশে পেস্ট করুন। রূপান্তর আপনার ব্রাউজারেই হয়, কোনো লেখা সার্ভারে যায় না।" />
      <Converter />
    </div>
  );
}
