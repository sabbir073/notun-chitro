import type { Metadata } from "next";
import Link from "next/link";
import { api } from "@/lib/api";
import type { Card } from "@/lib/types";
import { Crumbs, ListRow, PageTitle } from "@/components/Listing";
import { bnDate, bnNum } from "@/lib/bn";

export const metadata: Metadata = { title: "আর্কাইভ", description: "তারিখ ধরে পুরোনো খবর খুঁজুন।", alternates: { canonical: "/archive" } };
const shift = (d: string, n: number) => new Date(Date.parse(d + "T00:00:00Z") + n * 86400000).toISOString().slice(0, 10);

export default async function Page({ searchParams }: { searchParams: Promise<{ date?: string }> }) {
  const q = (await searchParams).date || "";
  const d = await api<{ date: string; items: Card[] }>(`/archive${/^\d{4}-\d{2}-\d{2}$/.test(q) ? `?date=${q}` : ""}`, { revalidate: 300 });
  const today = new Date(Date.now() + 6 * 3600000).toISOString().slice(0, 10);
  return (
    <div className="wrap py-6">
      <div className="max-w-[900px]">
        <Crumbs items={[{ name: "আর্কাইভ" }]} />
        <PageTitle title="আর্কাইভ" sub={`${bnDate(d.date + "T12:00:00+06:00")}: ${bnNum(d.items.length)}টি খবর`}>
          <form action="/archive" className="flex flex-wrap items-center gap-2 mt-4">
            <Link href={`/archive?date=${shift(d.date, -1)}`} className="border border-brand text-brand dark:text-accent rounded px-4 py-2 text-sm font-semibold">‹ আগের দিন</Link>
            <input type="date" name="date" defaultValue={d.date} max={today} aria-label="তারিখ" className="border border-rule rounded px-3 py-2 bg-surface" />
            <button className="bg-brand text-white rounded px-5 py-2 text-sm font-semibold">দেখুন</button>
            {d.date < today && <Link href={`/archive?date=${shift(d.date, 1)}`} className="border border-brand text-brand dark:text-accent rounded px-4 py-2 text-sm font-semibold">পরের দিন ›</Link>}
          </form>
        </PageTitle>
        {!d.items.length && <p className="text-ink3 py-16 text-center">এই তারিখে কোনো খবর নেই।</p>}
        {d.items.map((a) => <ListRow key={a.id} a={a} />)}
      </div>
    </div>
  );
}
