import Link from "next/link";
import { api } from "@/lib/api";
import type { Card } from "@/lib/types";
import { StoryCard } from "@/components/ui";

export default async function NotFound() {
  let latest: Card[] = [];
  try { latest = (await api<{ items: Card[] }>("/latest?per=4")).items; } catch {}
  return (
    <div className="wrap py-14">
      <div className="text-center max-w-[560px] mx-auto">
        <p className="h-serif font-bold text-[84px] leading-none text-brand dark:text-accent">৪০৪</p>
        <h1 className="h-serif font-bold text-[26px] mt-3">পাতাটি খুঁজে পাওয়া যায়নি</h1>
        <p className="text-ink2 mt-2">ঠিকানাটি ভুল হতে পারে, অথবা খবরটি সরিয়ে নেওয়া হয়েছে।</p>
        <form action="/search" className="flex gap-2 mt-6" role="search">
          <input name="q" placeholder="খবর খুঁজুন" aria-label="খুঁজুন" className="flex-1 border border-rule rounded px-4 py-2.5 bg-surface" />
          <button className="bg-brand text-white rounded px-6 font-semibold">খুঁজুন</button>
        </form>
        <Link href="/" className="inline-block mt-4 text-breaking font-semibold">‹ প্রচ্ছদে ফিরুন</Link>
      </div>
      {latest.length > 0 && <div className="grid grid-cols-2 md:grid-cols-4 gap-5 mt-12">{latest.map((a) => <StoryCard key={a.id} a={a} />)}</div>}
    </div>
  );
}
