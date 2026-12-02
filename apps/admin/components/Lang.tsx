"use client";
import { useEffect, useState } from "react";
import { getLang, setLang } from "@/lib/i18n";

/** Renders the CMS only in the browser, where the chosen language is known. */
export function LangGate({ children }: { children: React.ReactNode }) {
  const [ready, setReady] = useState(false);
  useEffect(() => { document.documentElement.lang = getLang(); setReady(true); }, []);
  return ready ? <>{children}</> : null;
}

/** English / বাংলা switch for the CMS interface. */
export function LangSwitch({ className = "" }: { className?: string }) {
  const lang = getLang();
  const cls = (on: boolean) => `px-2.5 py-1.5 text-[13px] font-bold ${on ? "bg-brand text-white" : "text-ink2 hover:bg-g50"}`;
  return (
    <span className={`inline-flex rounded-md border border-rule overflow-hidden ${className}`} role="group" aria-label="Language">
      <button type="button" aria-pressed={lang === "en"} className={cls(lang === "en")} onClick={() => lang !== "en" && setLang("en")}>English</button>
      <button type="button" aria-pressed={lang === "bn"} className={cls(lang === "bn")} onClick={() => lang !== "bn" && setLang("bn")}>{"বাংলা"}</button>
    </span>
  );
}
