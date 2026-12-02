import { permanentRedirect } from "next/navigation";
import { api } from "@/lib/api";

// A short is a video article; its canonical page is the article URL.
export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d+$/.test(id)) permanentRedirect("/shorts");
  const d = await api<{ article: { id: number; slug: string; section?: { slug: string } } }>(`/articles/${id}`, { tags: [`article:${id}`] });
  permanentRedirect(`/${d.article.section?.slug || "news"}/${d.article.id}/${d.article.slug}`);
}
