import { getLang } from "./i18n";

// Thin client for the Go admin API. Same-origin (see next.config.ts rewrites); the session lives in an HttpOnly cookie.
export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message); }
}

export async function api<T = any>(path: string, opts: { method?: string; body?: unknown; form?: FormData } = {}): Promise<T> {
  const headers: Record<string, string> = { "X-Requested-With": "nc-cms" }; // CSRF guard on the API requires this header
  let body: BodyInit | undefined;
  if (opts.form) body = opts.form;
  else if (opts.body !== undefined) { headers["Content-Type"] = "application/json"; body = JSON.stringify(opts.body); }
  const res = await fetch(`/api/v1/admin${path}`, { method: opts.method || (body ? "POST" : "GET"), headers, body, credentials: "same-origin", cache: "no-store" });
  const data = res.status === 204 ? null : await res.json().catch(() => null);
  if (!res.ok) {
    if (res.status === 401 && !path.startsWith("/auth/login") && typeof window !== "undefined" && location.pathname !== "/login") location.href = "/login";
    throw new ApiError(res.status, data?.error || `সার্ভার ত্রুটি (${res.status})`);
  }
  return data as T;
}

export const get = <T = any>(p: string) => api<T>(p);
export const post = <T = any>(p: string, body: unknown = {}) => api<T>(p, { method: "POST", body });
export const put = <T = any>(p: string, body: unknown = {}) => api<T>(p, { method: "PUT", body });
export const del = <T = any>(p: string) => api<T>(p, { method: "DELETE" });

const D = "০১২৩৪৫৬৭৮৯";
/** Bangla digits in the Bangla interface, Latin digits in the English one. */
export const bn = (v: unknown) => (getLang() === "bn" ? String(v ?? "").replace(/[0-9]/g, (d) => D[+d]) : String(v ?? ""));
export const bnInt = (n: number) => bn(new Intl.NumberFormat("en-IN").format(n || 0));
export function when(iso?: string | null) {
  if (!iso) return "";
  const d = new Date(iso);
  return bn(new Intl.DateTimeFormat("en-GB", { timeZone: "Asia/Dhaka", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", hour12: false }).format(d));
}
/** imgproxy source, base64url-encoded so the URL has no "//" for proxies to rewrite. */
export const srcPart = (key: string) => btoa(`s3://media/${key}`).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
export const thumb = (key?: string | null, w = 160, h = 100, fx = 0.5, fy = 0.5) => (key ? `/img/insecure/rs:fill:${w}:${h}:1/g:fp:${fx}:${fy}/${srcPart(key)}` : "");
/** datetime-local value (browser local time) ⇄ ISO */
export const toLocal = (iso?: string | null) => { if (!iso) return ""; const d = new Date(iso); return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16); };
export const fromLocal = (v: string) => (v ? new Date(v).toISOString() : null);
