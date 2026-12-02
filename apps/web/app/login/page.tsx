import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = { title: "লগইন", robots: { index: false } };

// Reader accounts (phone OTP, Google, Facebook) arrive in the next milestone.
export default function Page() {
  return (
    <div className="wrap py-16">
      <div className="max-w-[420px] mx-auto text-center border border-rule rounded-lg p-8 bg-surface">
        <h1 className="h-serif font-bold text-[26px] text-brand dark:text-accent mb-3">পাঠক অ্যাকাউন্ট</h1>
        <p className="text-ink2 mb-6">লগইন করে খবর সংরক্ষণ, বিষয় অনুসরণ ও মন্তব্য করার সুবিধা শিগগিরই আসছে। এখন লগইন ছাড়াই সব খবর পড়া যাবে।</p>
        <Link href="/" className="inline-block bg-brand text-white rounded px-6 py-2.5 font-semibold">প্রচ্ছদে ফিরুন</Link>
      </div>
    </div>
  );
}
