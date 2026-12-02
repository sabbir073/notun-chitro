import "server-only";
import { connection } from "next/server";
import { api, getBootstrap } from "./api";

export const esc = (s: string) => String(s ?? "").replace(/[<>&'"]/g, (c) => ({ "<": "&lt;", ">": "&gt;", "&": "&amp;", "'": "&apos;", '"': "&quot;" }[c]!));
export const xml = (body: string, maxAge = 300) => new Response(`<?xml version="1.0" encoding="UTF-8"?>\n${body}`, { headers: { "Content-Type": "application/xml; charset=utf-8", "Cache-Control": `public, s-maxage=${maxAge}, stale-while-revalidate=600` } });
export const text = (body: string, maxAge = 3600) => new Response(body, { headers: { "Content-Type": "text/plain; charset=utf-8", "Cache-Control": `public, s-maxage=${maxAge}` } });
export type Entry = { id: number; slug: string; section: string; headline: string; published_at: string; updated_at: string; image?: string };
export async function site() {
  await connection(); // never prerender feeds at build time
  const b = await getBootstrap();
  return { b, s: b.settings, base: String(b.settings.site_url || "http://localhost:3000").replace(/\/+$/, "") };
}
export const entries = (path: string) => api<Entry[]>(path, { revalidate: 300 });
