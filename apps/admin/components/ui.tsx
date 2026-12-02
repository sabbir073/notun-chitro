"use client";
import { t } from "@/lib/i18n";
import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";

// ───────── Toasts (big and obvious on purpose) ─────────
type Toast = { id: number; kind: "ok" | "err"; text: string };
const ToastCtx = createContext<(kind: "ok" | "err", text: string) => void>(() => {});
export const useToast = () => useContext(ToastCtx);

export function ToastHost({ children }: { children: React.ReactNode }) {
  const [list, setList] = useState<Toast[]>([]);
  const push = useCallback((kind: "ok" | "err", text: string) => {
    const id = Date.now() + Math.random();
    setList((l) => [...l, { id, kind, text }]);
    setTimeout(() => setList((l) => l.filter((t) => t.id !== id)), kind === "ok" ? 3500 : 7000);
  }, []);
  return (
    <ToastCtx.Provider value={push}>
      {children}
      <div className="fixed z-[100] top-4 left-1/2 -translate-x-1/2 flex flex-col gap-2 w-[min(92vw,460px)]" aria-live="assertive">
        {list.map((t) => (
          <div key={t.id} role="status" className={`rounded-lg px-5 py-3.5 text-white font-semibold shadow-xl text-base flex gap-3 items-start ${t.kind === "ok" ? "bg-accent" : "bg-danger"}`}>
            <span className="text-xl leading-none">{t.kind === "ok" ? "✓" : "!"}</span>
            <span>{t.text}</span>
          </div>
        ))}
      </div>
    </ToastCtx.Provider>
  );
}

/** Wraps an async action: shows success / error toasts and a busy flag. */
export function useAction() {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const run = useCallback(async <T,>(fn: () => Promise<T>, ok?: string): Promise<T | undefined> => {
    setBusy(true);
    try { const r = await fn(); if (ok) toast("ok", ok); return r; }
    catch (e: any) { toast("err", e?.message || "কাজটি সম্পন্ন হয়নি"); return undefined; }
    finally { setBusy(false); }
  }, [toast]);
  return { run, busy };
}

/** Loads data on mount; returns [data, reload, setData, error]. */
export function useLoad<T>(fn: () => Promise<T>, deps: unknown[] = []) {
  const [data, setData] = useState<T | null>(null);
  const [err, setErr] = useState("");
  const ref = useRef(fn); ref.current = fn;
  const reload = useCallback(() => ref.current().then((d) => { setData(d); setErr(""); }).catch((e) => setErr(e?.message || "লোড করা যায়নি")), []);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => { reload(); }, deps);
  return [data, reload, setData, err] as const;
}

// ───────── Basics ─────────
const BTN = { primary: "bg-brand text-white hover:bg-accent", ghost: "bg-white border border-rule text-ink hover:bg-g50", danger: "bg-danger text-white hover:opacity-90", soft: "bg-g50 text-brand hover:bg-[#d9eee2]" };
export function Btn({ kind = "primary", small, className = "", ...p }: React.ButtonHTMLAttributes<HTMLButtonElement> & { kind?: keyof typeof BTN; small?: boolean }) {
  return <button type="button" {...p} className={`rounded-md font-semibold whitespace-nowrap transition-colors ${small ? "px-3 py-1.5 text-[13px]" : "px-4 py-2 text-sm"} ${BTN[kind]} ${className}`} />;
}

export function PageHead({ title, sub, children }: { title: string; sub?: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-3 mb-5">
      <div>
        <h1 className="text-[22px] font-bold text-brand leading-tight">{title}</h1>
        {sub && <p className="text-ink2 text-sm mt-0.5">{sub}</p>}
      </div>
      <div className="flex flex-wrap gap-2">{children}</div>
    </div>
  );
}

export function Field({ label, help, children, className = "" }: { label: string; help?: string; children: React.ReactNode; className?: string }) {
  return (
    <label className={`flex flex-col gap-1 ${className}`}>
      <span className="text-[13px] font-semibold text-ink2">{label}</span>
      {children}
      {help && <span className="text-xs text-ink3">{help}</span>}
    </label>
  );
}

export function Toggle({ checked, onChange, label }: { checked: boolean; onChange: (v: boolean) => void; label?: string }) {
  return (
    <label className="inline-flex items-center gap-2.5 cursor-pointer select-none">
      <button type="button" role="switch" aria-checked={checked} aria-label={label || "চালু / বন্ধ"} onClick={() => onChange(!checked)} className={`w-11 h-6 rounded-full relative transition-colors ${checked ? "bg-accent" : "bg-[#c5cfc9]"}`}>
        <span className={`absolute top-0.5 w-5 h-5 bg-white rounded-full shadow transition-all ${checked ? "left-[22px]" : "left-0.5"}`} />
      </button>
      {label && <span className="text-sm font-semibold">{label}</span>}
    </label>
  );
}

export function Badge({ tone = "gray", children }: { tone?: "green" | "red" | "amber" | "gray" | "blue"; children: React.ReactNode }) {
  const c = { green: "bg-g50 text-accent", red: "bg-[#fde8e9] text-danger", amber: "bg-[#fff4d6] text-[#8a5a00]", gray: "bg-[#eef1ef] text-ink2", blue: "bg-[#e6f0ff] text-[#1d4fb8]" }[tone];
  return <span className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-bold whitespace-nowrap ${c}`}>{children}</span>;
}

export function Modal({ title, onClose, children, wide, footer }: { title: string; onClose: () => void; children: React.ReactNode; wide?: boolean; footer?: React.ReactNode }) {
  useEffect(() => {
    const h = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", h);
    return () => window.removeEventListener("keydown", h);
  }, [onClose]);
  return (
    <div className="fixed inset-0 z-50 bg-black/45 flex items-start justify-center p-4 overflow-y-auto" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div role="dialog" aria-modal="true" aria-label={title} className={`card w-full ${wide ? "max-w-[980px]" : "max-w-[560px]"} mt-[6vh] shadow-2xl`}>
        <div className="flex items-center justify-between px-5 py-3.5 border-b border-rule">
          <h2 className="font-bold text-lg">{title}</h2>
          <button onClick={onClose} aria-label="বন্ধ করুন" className="text-2xl leading-none text-ink3 hover:text-ink px-1">×</button>
        </div>
        <div className="p-5">{children}</div>
        {footer && <div className="px-5 py-3.5 border-t border-rule flex justify-end gap-2 bg-bg rounded-b-[10px]">{footer}</div>}
      </div>
    </div>
  );
}

export function Empty({ children }: { children: React.ReactNode }) {
  return <div className="text-center text-ink3 py-14">{children}</div>;
}
export function Loading() {
  return <div className="py-14 text-center text-ink3">লোড হচ্ছে…</div>;
}

/** Simple table: columns are render functions. */
export function Table<T>({ rows, cols, rowKey }: { rows: T[]; cols: { head: string; cell: (r: T) => React.ReactNode; className?: string }[]; rowKey: (r: T) => string | number }) {
  return (
    <div className="card overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="text-left text-ink2 bg-bg">{cols.map((c, i) => <th key={i} className={`font-semibold px-4 py-2.5 ${c.className || ""}`}>{c.head}</th>)}</tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={rowKey(r)} className="border-t border-rule hover:bg-[#fafcfb]">{cols.map((c, i) => <td key={i} className={`px-4 py-2.5 align-middle ${c.className || ""}`}>{c.cell(r)}</td>)}</tr>
          ))}
        </tbody>
      </table>
      {!rows.length && <Empty>কিছু নেই।</Empty>}
    </div>
  );
}

export function confirmAsk(text: string) {
  return typeof window !== "undefined" && window.confirm(t(text));
}
