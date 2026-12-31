"use client";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useContext, useEffect, useState } from "react";
import QRCode from "qrcode";
import { get, post } from "@/lib/api";
import { installAvro, setAvro, useAvro } from "@/lib/avro";
import { LangSwitch } from "@/components/Lang";
import { Btn, Field, Loading, ToastHost, useAction } from "@/components/ui";

export type Me = { id: number; email: string; name: string; role_key: string; role_name: string; permissions: string[]; totp_enabled: boolean; require_2fa: boolean };
type MeRes = { user: Me; mfa_required: boolean; mfa_setup_required: boolean };
const MeCtx = createContext<{ me: Me; can: (p: string) => boolean; site: string }>({ me: {} as Me, can: () => false, site: "" });
export const useMe = () => useContext(MeCtx);

const NAV: { group: string; items: { href: string; label: string; perm?: string }[] }[] = [
  { group: "নিউজরুম", items: [
    { href: "/", label: "ড্যাশবোর্ড" },
    { href: "/articles", label: "সব খবর" },
    { href: "/articles/new", label: "+ নতুন খবর", perm: "article.create" },
    { href: "/media", label: "মিডিয়া লাইব্রেরি" },
    { href: "/homepage", label: "প্রচ্ছদ সাজান", perm: "homepage.arrange" },
    { href: "/breaking", label: "ব্রেকিং নিউজ", perm: "breaking.manage" },
    { href: "/comments", label: "মন্তব্য", perm: "comment.moderate" },
    { href: "/push", label: "পুশ নোটিফিকেশন", perm: "article.publish.breaking" },
    { href: "/analytics", label: "অ্যানালিটিক্স", perm: "analytics.view" },
  ] },
  { group: "কাঠামো", items: [
    { href: "/sections", label: "বিভাগ (ক্যাটাগরি)", perm: "section.manage" },
    { href: "/menus", label: "মেনু ও মেগা মেনু", perm: "menu.manage" },
    { href: "/tags", label: "ট্যাগ, বিষয় ও ঘটনা", perm: "tag.manage" },
    { href: "/pages", label: "স্থির পাতা", perm: "page.manage" },
    { href: "/widgets", label: "উইজেট ডেটা", perm: "widget.manage" },
    { href: "/polls", label: "অনলাইন ভোট", perm: "poll.manage" },
    { href: "/ads", label: "বিজ্ঞাপন", perm: "ads.manage" },
  ] },
  { group: "প্রশাসন", items: [
    { href: "/users", label: "ব্যবহারকারী", perm: "user.manage" },
    { href: "/readers", label: "পাঠক অ্যাকাউন্ট", perm: "comment.moderate" },
    { href: "/roles", label: "ভূমিকা ও অনুমতি", perm: "user.manage" },
    { href: "/settings", label: "সেটিংস", perm: "settings.manage" },
    { href: "/audit", label: "অডিট লগ", perm: "audit.view" },
    { href: "/account", label: "আমার অ্যাকাউন্ট" },
  ] },
];

/** Two-step verification gate: first-time setup (QR) for roles that require it. */
function TwoFASetup({ onDone }: { onDone: () => void }) {
  const [setup, setSetup] = useState<{ secret: string; otpauth_url: string } | null>(null);
  const [qr, setQr] = useState("");
  const [code, setCode] = useState("");
  const { run, busy } = useAction();
  useEffect(() => { post("/auth/2fa/setup").then(async (s) => { setSetup(s); setQr(await QRCode.toDataURL(s.otpauth_url, { width: 220, margin: 1 })); }).catch(() => {}); }, []);
  return (
    <div className="min-h-screen grid place-items-center p-4">
      <div className="card p-7 w-full max-w-[440px]">
        <h1 className="text-xl font-bold text-brand">২-ধাপ যাচাই চালু করুন</h1>
        <p className="text-ink2 text-sm mt-1 mb-4">আপনার ভূমিকার জন্য এটি বাধ্যতামূলক। Google Authenticator বা Authy অ্যাপ দিয়ে QR কোডটি স্ক্যান করুন, তারপর অ্যাপে দেখানো ৬ সংখ্যার কোড লিখুন।</p>
        {!setup ? <Loading /> : (
          <>
            {qr && <img src={qr} alt="QR কোড" width={220} height={220} className="mx-auto border border-rule rounded" />}
            <p className="text-xs text-ink3 text-center mt-2 break-all">স্ক্যান না হলে এই কোড লিখুন: <b className="text-ink">{setup.secret}</b></p>
            <form className="mt-4 flex gap-2" onSubmit={(e) => { e.preventDefault(); run(() => post("/auth/2fa/verify", { code }), "২-ধাপ যাচাই চালু হয়েছে").then((r) => r && onDone()); }}>
              <input className="inp text-center tracking-[.4em] text-lg" inputMode="numeric" maxLength={6} placeholder="••••••" value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))} autoFocus />
              <button className="rounded-md bg-brand text-white font-semibold px-5" disabled={busy || code.length !== 6}>যাচাই</button>
            </form>
          </>
        )}
      </div>
    </div>
  );
}

export function Shell({ children }: { children: React.ReactNode }) {
  const [res, setRes] = useState<MeRes | null>(null);
  const [open, setOpen] = useState(false);
  const path = usePathname();
  const router = useRouter();
  const [site, setSite] = useState("/");
  const avro = useAvro();
  useEffect(() => { installAvro(); }, []);
  useEffect(() => {
    fetch("/site-url").then((r) => r.json()).then((d) => setSite(d.url)).catch(() => {});
  }, []);
  const load = () => get<MeRes>("/auth/me").then(setRes).catch(() => router.replace("/login"));
  useEffect(() => { load(); /* eslint-disable-next-line */ }, []);
  useEffect(() => setOpen(false), [path]);

  if (!res) return <Loading />;
  if (res.mfa_required && !res.mfa_setup_required) { if (typeof window !== "undefined") location.href = "/login"; return <Loading />; }
  if (res.mfa_setup_required) return <ToastHost><TwoFASetup onDone={load} /></ToastHost>;

  const me = res.user;
  const can = (p: string) => me.permissions.includes(p);
  const active = (href: string) => (href === "/" ? path === "/" : href === "/articles" ? path === "/articles" || (/^\/articles\/\d+/.test(path)) : path.startsWith(href));
  return (
    <MeCtx.Provider value={{ me, can, site }}>
      <ToastHost>
        <div className="min-h-screen lg:grid lg:grid-cols-[240px_1fr]">
          <aside className={`${open ? "block" : "hidden"} lg:block bg-brand text-white overflow-y-auto fixed inset-0 z-40 lg:sticky lg:inset-auto lg:top-0 lg:h-screen lg:z-auto`}>
            <div className="p-4 flex items-center justify-between">
              <Link href="/" className="bg-white rounded px-2 py-1 inline-block"><img src="/logo.png" alt="আজকের আলোকিত সকাল" width={150} height={40} /></Link>
              <button className="lg:hidden text-2xl" onClick={() => setOpen(false)} aria-label="বন্ধ">×</button>
            </div>
            <nav className="px-3 pb-6">
              {NAV.map((g) => {
                const items = g.items.filter((i) => !i.perm || can(i.perm));
                if (!items.length) return null;
                return (
                  <div key={g.group} className="mt-3">
                    <div className="px-3 text-[11px] font-bold tracking-wide text-white/75 mb-1">{g.group}</div>
                    {items.map((i) => (
                      <Link key={i.href} href={i.href} className={`block rounded-md px-3 py-[7px] text-[14.5px] font-semibold ${active(i.href) ? "bg-white text-brand" : "text-white/90 hover:bg-white/10"}`}>{i.label}</Link>
                    ))}
                  </div>
                );
              })}
            </nav>
          </aside>
          <div className="min-w-0">
            <header className="bg-white border-b border-rule h-14 flex items-center justify-between px-4 lg:px-6 sticky top-0 z-30">
              <button className="lg:hidden text-xl font-bold" onClick={() => setOpen(true)} aria-label="মেনু">☰</button>
              <a href={site} target="_blank" rel="noopener" className="text-sm font-semibold text-accent hidden sm:block">সাইট দেখুন ↗</a>
              <div className="flex items-center gap-3 text-sm">
                <LangSwitch />
                <button onClick={() => setAvro(!avro)} aria-pressed={avro} title="অভ্র ফনেটিক চালু/বন্ধ (Ctrl+M)" className={`rounded-md border px-2.5 py-1.5 text-[13px] font-bold ${avro ? "bg-brand text-white border-brand" : "border-rule text-ink2"}`}>{avro ? "টাইপিং: অভ্র" : "টাইপিং: English"}</button>
                <span className="text-right leading-tight"><b className="block">{me.name}</b><span className="text-ink3 text-xs">{me.role_name}</span></span>
                <Btn kind="ghost" small onClick={() => post("/auth/logout").finally(() => (location.href = "/login"))}>লগআউট</Btn>
              </div>
            </header>
            <main className="p-4 lg:p-6 max-w-[1280px]">{children}</main>
          </div>
        </div>
      </ToastHost>
    </MeCtx.Provider>
  );
}

export { Field };
