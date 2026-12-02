"use client";
import { useSyncExternalStore } from "react";

/** Client-side reader state: account, saved stories and first-party events. */
export type Reader = { id: number; email: string; name: string; avatar_url: string; district_id: number | null; upazila_id: number | null; interests: number[]; has_password: boolean };
type State = { ready: boolean; reader: Reader | null; saved: number[] };

const API = "/api/v1/public";
let state: State = { ready: false, reader: null, saved: [] };
const subs = new Set<() => void>();
let started = false;

const set = (s: Partial<State>) => { state = { ...state, ...s }; subs.forEach((f) => f()); };
const localSaved = (): number[] => { try { return JSON.parse(localStorage.getItem("saved") || "[]"); } catch { return []; } };
const storeSaved = (ids: number[]) => { try { localStorage.setItem("saved", JSON.stringify(ids.slice(0, 200))); } catch {} };

export async function call<T = any>(path: string, body?: unknown, method = "POST"): Promise<T> {
  const res = await fetch(API + path, {
    method, credentials: "same-origin",
    headers: { "Content-Type": "application/json", "X-Requested-With": "fetch" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "সমস্যা হয়েছে, আবার চেষ্টা করুন");
  return data;
}

export async function refreshReader() {
  try {
    const d = await fetch(API + "/me", { credentials: "same-origin" }).then((r) => r.json());
    if (d.reader) {
      const local = localSaved();
      const missing = local.filter((id) => !d.saved.includes(id));
      if (missing.length) {
        const merged = await call("/me/saved/sync", { ids: missing }).catch(() => d);
        d.saved = merged.saved || d.saved;
      }
      storeSaved(d.saved);
      set({ ready: true, reader: d.reader, saved: d.saved });
    } else set({ ready: true, reader: null, saved: localSaved() });
  } catch { set({ ready: true, reader: null, saved: localSaved() }); }
}

function subscribe(f: () => void) {
  subs.add(f);
  if (!started) { started = true; refreshReader(); }
  return () => { subs.delete(f); };
}
const server: State = { ready: false, reader: null, saved: [] };
export const useReader = () => useSyncExternalStore(subscribe, () => state, () => server);

export async function logout() {
  await call("/auth/logout").catch(() => {});
  set({ reader: null });
}

/** Saves or removes a story. Works without an account; with offline reading on, the page is kept for reading without internet. */
export async function toggleSave(id: number, url: string, offline: boolean) {
  const has = state.saved.includes(id);
  const next = has ? state.saved.filter((x) => x !== id) : [id, ...state.saved];
  storeSaved(next);
  set({ saved: next });
  if (state.reader) call(`/me/saved/${id}`, undefined, has ? "DELETE" : "PUT").catch(() => {});
  if (!has) track("save", { a: id });
  if (offline && "caches" in window) {
    try {
      const c = await caches.open("saved-v1");
      if (has) await c.delete(url); else await c.add(url);
    } catch {}
  }
  return !has;
}

function sessionId() {
  try {
    const day = new Date().toISOString().slice(0, 10);
    const cur = JSON.parse(localStorage.getItem("sid") || "null");
    if (cur?.day === day) return cur.id as string;
    const id = Math.random().toString(36).slice(2, 12) + Date.now().toString(36).slice(-4);
    localStorage.setItem("sid", JSON.stringify({ id, day }));
    return id;
  } catch { return ""; }
}

/** Sends an anonymous first-party event. No personal data: a random per-day id, the path and the referrer. */
export function track(t: string, e: { a?: number; p?: string } = {}) {
  try {
    const body = JSON.stringify({ events: [{ t, a: e.a, p: e.p ?? location.pathname, r: document.referrer, s: sessionId() }] });
    if (!navigator.sendBeacon?.(API + "/events", new Blob([body], { type: "text/plain" }))) fetch(API + "/events", { method: "POST", body, keepalive: true }).catch(() => {});
  } catch {}
}

export function viewPayload() {
  return JSON.stringify({ p: location.pathname, r: document.referrer, s: sessionId() });
}

/** Recently read story ids on this device, used to personalise without an account. */
export function rememberRead(id: number, sectionId?: number) {
  try {
    const read: number[] = JSON.parse(localStorage.getItem("read") || "[]");
    localStorage.setItem("read", JSON.stringify([id, ...read.filter((x) => x !== id)].slice(0, 60)));
    if (sectionId) {
      const secs: Record<string, number> = JSON.parse(localStorage.getItem("read-sections") || "{}");
      secs[sectionId] = (secs[sectionId] || 0) + 1;
      localStorage.setItem("read-sections", JSON.stringify(secs));
    }
  } catch {}
}
export function deviceSignals() {
  try {
    const read: number[] = JSON.parse(localStorage.getItem("read") || "[]");
    const secs: Record<string, number> = JSON.parse(localStorage.getItem("read-sections") || "{}");
    const top = Object.entries(secs).sort((a, b) => b[1] - a[1]).slice(0, 5).map((x) => x[0]);
    const chosen: number[] = JSON.parse(localStorage.getItem("interests") || "[]");
    const my = JSON.parse(localStorage.getItem("my-district") || "null");
    return { read, sections: [...new Set([...chosen.map(String), ...top])], district: my?.dis || 0 };
  } catch { return { read: [], sections: [], district: 0 }; }
}
