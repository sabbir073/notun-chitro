import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = { title: "ইন্টারনেট সংযোগ নেই", robots: { index: false } };

export default function Page() {
  return (
    <div className="wrap py-20 text-center">
      <h1 className="h-serif font-bold text-[28px] text-brand dark:text-accent mb-3">ইন্টারনেট সংযোগ নেই</h1>
      <p className="text-ink2 mb-6">সংযোগ ফিরে এলে পাতাটি আবার খুলুন। আপনার সংরক্ষিত খবরগুলো সংযোগ ছাড়াও পড়া যাবে।</p>
      <Link href="/saved" className="inline-block bg-brand text-white rounded px-6 py-2.5 font-semibold">সংরক্ষিত খবর</Link>
    </div>
  );
}
