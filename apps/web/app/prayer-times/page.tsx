import type { Metadata } from "next";
import { getBootstrap } from "@/lib/api";
import { Crumbs, PageTitle } from "@/components/Listing";
import { bangabda, bnDate, hijri } from "@/lib/bn";

export const metadata: Metadata = { title: "নামাজের সময়সূচি", description: "আজকের নামাজ, সেহরি ও ইফতারের সময়।", alternates: { canonical: "/prayer-times" } };
export const revalidate = 600;

export default async function Page() {
  const b = await getBootstrap();
  const w = b.widgets.prayer;
  const now = new Date();
  return (
    <div className="wrap py-6">
      <div className="max-w-[640px] mx-auto">
        <Crumbs items={[{ name: "নামাজের সময়সূচি" }]} />
        <PageTitle title="নামাজের সময়সূচি" sub={`${w?.city || "ঢাকা"} · ${bnDate(now)} · ${bangabda(now)} · ${hijri(now, Number(b.settings.hijri_adjust_days) || 0)}`} />
        {!w?.rows?.length ? <p className="text-ink3 py-10 text-center">সময়সূচি এখনো তৈরি হয়নি।</p> : (
          <table className="w-full text-lg">
            <tbody>
              {w.rows.map((r) => (
                <tr key={r.label} className="border-b border-rule">
                  <th scope="row" className="text-left font-semibold py-3.5">{r.label}</th>
                  <td className="text-right h-serif font-bold text-brand dark:text-accent text-[22px]">{r.value}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <p className="text-[13px] text-ink3 mt-4">{w?.note as string || "সময় স্থানীয় হিসাবে গণনা করা। এলাকাভেদে এক থেকে দুই মিনিট কমবেশি হতে পারে।"}</p>
      </div>
    </div>
  );
}
