import { notFound, permanentRedirect } from "next/navigation";
import { api } from "@/lib/api";

/** /?p=123 of the old WordPress site (see next.config.ts). */
export async function GET(_: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const old = /^\d+$/.test(id) ? await api<{ path: string } | null>(`/legacy?p=${id}`, { revalidate: 3600, allow404: true }) : null;
  if (!old) notFound();
  permanentRedirect(old.path);
}
