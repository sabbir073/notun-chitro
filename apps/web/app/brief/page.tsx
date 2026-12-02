import type { Metadata } from "next";
import { getBootstrap } from "@/lib/api";
import { Crumbs, PageTitle } from "@/components/Listing";
import { bnDate, bnNum } from "@/lib/bn";

export const metadata: Metadata = { title: "আজকের ব্রিফ", description: "৫ মিনিটে আজকের গুরুত্বপূর্ণ সব খবর।", alternates: { canonical: "/brief" } };

export default async function Page() {
  const b = await getBootstrap();
  const w = b.widgets.daily_brief;
  return (
    <div className="wrap py-6">
      <div className="max-w-[780px] mx-auto">
        <Crumbs items={[{ name: "আজকের ব্রিফ" }]} />
        <PageTitle title={w?.title || "আজকের ব্রিফ"} sub={[w?.edition, w?.updated_at && bnDate(w.updated_at, true)].filter(Boolean).join(" · ")} />
        {!w?.items?.length ? <p className="text-ink3 py-10 text-center">আজকের ব্রিফ এখনো প্রকাশিত হয়নি।</p> : (
          <ol className="flex flex-col">
            {w.items.map((t, i) => (
              <li key={i} className="flex gap-4 py-4 border-b border-rule">
                <span className="h-serif font-bold text-[28px] leading-none text-breaking w-8 shrink-0">{bnNum(i + 1)}</span>
                <p className="h-serif text-[19px] leading-[1.6]">{t}</p>
              </li>
            ))}
          </ol>
        )}
        {w?.note && <p className="text-[13px] text-ink3 mt-4">{w.note}</p>}
      </div>
    </div>
  );
}
