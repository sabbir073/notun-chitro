import "server-only";
import { notFound } from "next/navigation";
import type { Bootstrap } from "./types";

const API = process.env.API_INTERNAL_URL || "http://localhost:8080";

/**
 * Server-side fetch from the Go API with Next.js data cache (layer 2).
 * Every response is tagged "content" so the worker can revalidate on publish.
 */
export async function api<T>(path: string, opts: { tags?: string[]; revalidate?: number; allow404?: boolean } = {}): Promise<T> {
  const res = await fetch(`${API}/api/v1/public${path}`, {
    next: { tags: ["content", ...(opts.tags || [])], revalidate: opts.revalidate ?? 300 },
  });
  if (res.status === 404) {
    if (opts.allow404) return null as T;
    notFound();
  }
  if (!res.ok) throw new Error(`API ${path} → ${res.status}`);
  return res.json();
}

export const getBootstrap = () => api<Bootstrap>("/bootstrap", { tags: ["layout"], revalidate: 300 });

export function articleUrl(a: { id: number; slug: string; section?: { slug: string } | null }) {
  return `/${a.section?.slug || "news"}/${a.id}/${a.slug}`;
}
