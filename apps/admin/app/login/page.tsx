"use client";
import { useState } from "react";
import { post } from "@/lib/api";
import { LangSwitch } from "@/components/Lang";

export default function Login() {
  const [email, setEmail] = useState(""), [password, setPassword] = useState(""), [code, setCode] = useState("");
  const [needCode, setNeedCode] = useState(false);
  const [err, setErr] = useState(""), [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true); setErr("");
    try {
      const r = await post("/auth/login", { email, password, code });
      if (r.mfa_required && !r.mfa_setup_required) { setNeedCode(true); if (code) setErr("যাচাই কোড সঠিক নয়"); }
      else location.href = "/";
    } catch (e: any) { setErr(e.message); }
    setBusy(false);
  }
  return (
    <div className="min-h-screen grid place-items-center p-4">
      <form onSubmit={submit} className="card p-7 w-full max-w-[400px] flex flex-col gap-4">
        <img src="/logo.png" alt="আজকের আলোকিত সকাল" width={240} height={63} className="mx-auto" />
        <h1 className="text-center font-bold text-lg text-brand">CMS লগইন</h1>
        <LangSwitch className="self-center" />
        {err && <div role="alert" className="bg-[#fde8e9] text-danger font-semibold rounded-md px-4 py-2.5 text-sm">{err}</div>}
        {!needCode ? (
          <>
            <label className="flex flex-col gap-1 text-sm font-semibold">ইমেইল<input className="inp" type="email" autoComplete="username" required value={email} onChange={(e) => setEmail(e.target.value)} autoFocus /></label>
            <label className="flex flex-col gap-1 text-sm font-semibold">পাসওয়ার্ড<input className="inp" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} /></label>
          </>
        ) : (
          <label className="flex flex-col gap-1 text-sm font-semibold">অথেনটিকেটর অ্যাপের ৬ সংখ্যার কোড
            <input className="inp text-center tracking-[.4em] text-lg" inputMode="numeric" maxLength={6} value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))} autoFocus />
          </label>
        )}
        <button className="rounded-md bg-brand text-white font-semibold py-2.5 hover:bg-accent" disabled={busy}>{busy ? "অপেক্ষা করুন…" : needCode ? "যাচাই করুন" : "লগইন"}</button>
      </form>
    </div>
  );
}
