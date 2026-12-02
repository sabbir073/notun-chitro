"use client";
import { useState } from "react";
import { bijoyToUnicode } from "@/lib/bijoy";
import { bnNum } from "@/lib/bn";

export function Converter() {
  const [src, setSrc] = useState("");
  const [copied, setCopied] = useState(false);
  const out = bijoyToUnicode(src);
  const box = "w-full h-[320px] border border-rule rounded p-4 bg-surface text-lg leading-relaxed resize-y";
  return (
    <div className="grid gap-5 md:grid-cols-2">
      <label className="flex flex-col gap-2">
        <span className="font-semibold">বিজয় লেখা</span>
        <textarea className={box} style={{ fontFamily: "SutonnyMJ, monospace" }} value={src} onChange={(e) => { setSrc(e.target.value); setCopied(false); }} placeholder="Avgvi †mvbvi evsjv" />
        <button type="button" onClick={() => setSrc("")} className="self-start border border-rule rounded px-4 py-2 text-sm font-semibold">মুছুন</button>
      </label>
      <label className="flex flex-col gap-2">
        <span className="font-semibold">ইউনিকোড বাংলা <span className="text-ink3 text-sm font-normal">({bnNum(out.length)} অক্ষর)</span></span>
        <textarea className={box} value={out} readOnly />
        <button type="button" onClick={() => navigator.clipboard?.writeText(out).then(() => setCopied(true))} className={`self-start rounded px-5 py-2 text-sm font-semibold text-white ${copied ? "bg-accent" : "bg-brand"}`}>{copied ? "✓ কপি হয়েছে" : "কপি করুন"}</button>
      </label>
    </div>
  );
}
