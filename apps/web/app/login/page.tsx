import type { Metadata } from "next";
import { getBootstrap } from "@/lib/api";
import { LoginForm } from "@/components/Reader";

export const metadata: Metadata = { title: "লগইন", robots: { index: false } };

export default async function Page() {
  const { settings: s } = await getBootstrap();
  if (!s.reader_login_enabled) return <div className="wrap py-16 text-center text-ink2">পাঠক লগইন এখন বন্ধ আছে। লগইন ছাড়াই সব খবর পড়া যাবে।</div>;
  return <div className="wrap py-10 md:py-14"><LoginForm googleClientId={s.google_client_id || undefined} /></div>;
}
