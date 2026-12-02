import { revalidatePath, revalidateTag } from "next/cache";
import { NextResponse } from "next/server";

// Called by the Go worker after every publish/update (cache layer 2).
export async function POST(req: Request) {
  if (req.headers.get("x-revalidate-secret") !== (process.env.REVALIDATE_SECRET || "dev-revalidate-secret")) {
    return NextResponse.json({ error: "forbidden" }, { status: 403 });
  }
  const { tags = [], paths = [] } = (await req.json().catch(() => ({}))) as { tags?: string[]; paths?: string[] };
  for (const t of tags) revalidateTag(t, { expire: 0 });
  for (const p of paths) revalidatePath(p);
  return NextResponse.json({ ok: true, tags: tags.length, paths: paths.length });
}
