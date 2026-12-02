"use client";
import { useState } from "react";
import { post } from "@/lib/api";
import { Badge, Btn, Field, PageHead, useAction } from "@/components/ui";
import { useMe } from "@/components/Shell";

export default function Account() {
  const { me } = useMe();
  const [cur, setCur] = useState(""), [nw, setNw] = useState(""), [again, setAgain] = useState("");
  const { run, busy } = useAction();
  return (
    <>
      <PageHead title="আমার অ্যাকাউন্ট" />
      <div className="grid lg:grid-cols-2 gap-4">
        <div className="card p-5">
          <div className="font-bold mb-3">প্রোফাইল</div>
          <dl className="text-sm grid grid-cols-[110px_1fr] gap-y-2">
            <dt className="text-ink3">নাম</dt><dd className="font-semibold">{me.name}</dd>
            <dt className="text-ink3">ইমেইল</dt><dd>{me.email}</dd>
            <dt className="text-ink3">ভূমিকা</dt><dd>{me.role_name}</dd>
            <dt className="text-ink3">২-ধাপ যাচাই</dt><dd>{me.totp_enabled ? <Badge tone="green">চালু</Badge> : <Badge>বন্ধ</Badge>}</dd>
          </dl>
        </div>
        <form className="card p-5 flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); if (nw !== again) return run(() => Promise.reject(new Error("নতুন পাসওয়ার্ড দুটি মিলছে না"))); run(() => post("/auth/password", { current: cur, new: nw }), "পাসওয়ার্ড বদলানো হয়েছে").then((r) => r && (setCur(""), setNw(""), setAgain(""))); }}>
          <div className="font-bold">পাসওয়ার্ড বদলান</div>
          <Field label="বর্তমান পাসওয়ার্ড"><input className="inp" type="password" autoComplete="current-password" required value={cur} onChange={(e) => setCur(e.target.value)} /></Field>
          <Field label="নতুন পাসওয়ার্ড" help="কমপক্ষে ১০ অক্ষর"><input className="inp" type="password" autoComplete="new-password" required value={nw} onChange={(e) => setNw(e.target.value)} /></Field>
          <Field label="নতুন পাসওয়ার্ড আবার"><input className="inp" type="password" autoComplete="new-password" required value={again} onChange={(e) => setAgain(e.target.value)} /></Field>
          <button className="self-start rounded-md bg-brand text-white font-semibold px-4 py-2 text-sm" disabled={busy}>পাসওয়ার্ড বদলান</button>
        </form>
      </div>
    </>
  );
}
