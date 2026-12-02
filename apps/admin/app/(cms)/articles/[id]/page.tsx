"use client";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { bnInt, del, fromLocal, get, post, put, thumb, toLocal, when } from "@/lib/api";
import { Badge, Btn, confirmAsk, Field, Loading, Modal, Toggle, useAction, useLoad, useToast } from "@/components/ui";
import { RichText } from "@/components/RichText";
import { AiPanel } from "@/components/AiPanel";
import { MediaInput, MediaPicker, type MediaItem } from "@/components/Media";
import { useMe } from "@/components/Shell";
import { STATUS } from "@/lib/status";

type Loc = { division_id: number | null; district_id: number | null; upazila_id: number | null };

function Box({ title, children, open = true }: { title: string; children: React.ReactNode; open?: boolean }) {
  return (
    <details className="card" open={open}>
      <summary className="px-4 py-2.5 font-bold select-none">{title}</summary>
      <div className="px-4 pb-4 flex flex-col gap-3">{children}</div>
    </details>
  );
}

export default function ArticleEditor() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const { can, site } = useMe();
  const toast = useToast();
  const { run, busy } = useAction();
  const [a, setA] = useState<any | null>(null);
  const [meta, setMeta] = useState<{ can_edit: boolean; can_publish: boolean; corrections: any[] }>({ can_edit: true, can_publish: false, corrections: [] });
  const [look] = useLoad(() => Promise.all([get("/lookups"), get("/locations"), get("/tags")]).then(([l, loc, tags]) => ({ ...l, loc, tags })));
  const [tags, setTags] = useState<any[]>([]);
  const [tagQ, setTagQ] = useState("");
  const [dirty, setDirty] = useState(false);
  const [lockErr, setLockErr] = useState("");
  const [modal, setModal] = useState<"" | "schedule" | "unpublish" | "revisions" | "correction" | "gallery">("");
  const [text, setText] = useState("");
  const [revs, setRevs] = useState<any[]>([]);
  const [live, setLive] = useState<any[]>([]);
  const [liveForm, setLiveForm] = useState({ title: "", body: "", is_key: false, is_pinned: false });
  const [words, setWords] = useState(0);
  const body = useRef<{ html: string; json: any }>({ html: "", json: null });
  const creating = useRef(false);
  const slugTouched = useRef(false);

  const load = useCallback(async (aid: string) => {
    const d = await get(`/articles/${aid}`);
    body.current = { html: d.article.body_html, json: d.article.body };
    setA(d.article); setMeta({ can_edit: d.can_edit, can_publish: d.can_publish, corrections: d.corrections || [] }); setDirty(false);
    if (d.article.type === "live") get(`/articles/${aid}/live`).then(setLive).catch(() => {});
  }, []);

  // "new" creates an empty draft straight away, so autosave / media / lock all have an id to work with.
  useEffect(() => {
    if (id === "new") {
      if (creating.current) return;
      creating.current = true;
      post("/articles", { type: "news", headline: "" }).then((r) => router.replace(`/articles/${r.id}`)).catch((e) => toast("err", e.message));
      return;
    }
    load(id).catch((e) => toast("err", e.message));
    post(`/articles/${id}/lock`).catch((e) => setLockErr(e.message));
    const t = setInterval(() => post(`/articles/${id}/lock`).catch(() => {}), 120000);
    return () => { clearInterval(t); del(`/articles/${id}/lock`).catch(() => {}); };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id]);
  useEffect(() => { if (look) setTags(look.tags); }, [look]);
  useEffect(() => {
    const h = (e: BeforeUnloadEvent) => { if (dirty) e.preventDefault(); };
    window.addEventListener("beforeunload", h);
    return () => window.removeEventListener("beforeunload", h);
  }, [dirty]);

  const set = (p: any) => { setA((x: any) => ({ ...x, ...p })); setDirty(true); };
  const payload = () => ({ ...a, body: body.current.json || a.body, body_html: body.current.html, headline: a.headline === "শিরোনামহীন খসড়া" ? "" : a.headline,
    // Until first publish the address follows the headline (the API builds it when slug is empty); afterwards it never changes by itself.
    slug: !a.first_published_at && !slugTouched.current ? "" : a.slug });
  const save = async (quiet = false) => {
    if (!a.headline?.trim() || a.headline === "শিরোনামহীন খসড়া") { toast("err", "আগে শিরোনাম লিখুন"); return false; }
    const r = await run(() => put(`/articles/${id}`, payload()), quiet ? undefined : "সংরক্ষণ হয়েছে");
    if (!r) return false;
    body.current = { html: r.article.body_html, json: r.article.body };
    setA(r.article); setDirty(false);
    return true;
  };
  // Ctrl/Cmd+S
  const saveRef = useRef(save); saveRef.current = save;
  useEffect(() => {
    const h = (e: KeyboardEvent) => { if ((e.ctrlKey || e.metaKey) && e.key === "s") { e.preventDefault(); saveRef.current(); } };
    window.addEventListener("keydown", h);
    return () => window.removeEventListener("keydown", h);
  }, []);

  if (!a || !look) return <Loading />;
  const ro = !meta.can_edit || !!lockErr;
  const st = STATUS[a.status] || { label: a.status, tone: "gray" as const };
  const act = async (fn: () => Promise<any>, ok: string) => { if (dirty && !(await save(true))) return; const r = await run(fn, ok); if (r) { setModal(""); load(id); } };
  const locs: Loc[] = a.locations || [];
  const setLoc = (i: number, p: Partial<Loc>) => set({ locations: locs.map((l, j) => (j === i ? { ...l, ...p } : l)) });
  const tagHits = tagQ.trim() ? tags.filter((t) => t.name.includes(tagQ.trim()) && !a.tag_ids.includes(t.id)).slice(0, 8) : [];
  const addTag = async () => {
    const name = tagQ.trim(); if (!name) return;
    const t = await run(() => post("/tags", { name, kind: "tag" }));
    if (t?.id) { setTags([...tags, t]); set({ tag_ids: [...a.tag_ids, t.id] }); setTagQ(""); }
  };
  const gallery: MediaItem[] = a.gallery || [];
  const hl = a.headline === "শিরোনামহীন খসড়া" ? "" : a.headline;

  return (
    <>
      <div className="flex flex-wrap items-center gap-2 mb-4 sticky top-14 z-20 bg-bg py-2 -mt-2">
        <Btn kind="ghost" small onClick={() => router.push("/articles")}>‹ সব খবর</Btn>
        <Badge tone={st.tone}>{st.label}</Badge>
        {dirty && <span className="text-[13px] text-danger font-semibold">● সংরক্ষণ হয়নি</span>}
        {a.status === "scheduled" && <span className="text-[13px] text-ink2">প্রকাশ হবে: {when(a.scheduled_at)}</span>}
        <span className="flex-1" />
        <span className="text-[13px] text-ink3 hidden md:inline">{bnInt(words || a.word_count)} শব্দ</span>
        <Btn kind="ghost" small onClick={() => get(`/articles/${id}/revisions`).then((r) => { setRevs(r); setModal("revisions"); })}>ইতিহাস</Btn>
        {a.status === "published" && <a className="rounded-md border border-rule bg-white px-3 py-1.5 text-[13px] font-semibold" target="_blank" rel="noopener" href={`${site}/${a.section?.slug || "news"}/${a.id}/${a.slug}`}>সাইটে দেখুন ↗</a>}
        {!ro && <Btn kind="soft" onClick={() => save()} disabled={busy}>{busy ? "…" : "সংরক্ষণ"}</Btn>}
        {!ro && a.status === "draft" && !meta.can_publish && <Btn onClick={() => act(() => post(`/articles/${id}/submit`), "রিভিউর জন্য পাঠানো হয়েছে")} disabled={busy}>রিভিউতে পাঠান</Btn>}
        {!ro && meta.can_publish && a.status !== "published" && <><Btn kind="ghost" onClick={() => { setText(""); setModal("schedule"); }}>সময় নির্ধারণ</Btn><Btn onClick={() => act(() => post(`/articles/${id}/publish`), "প্রকাশিত হয়েছে। সাইটে কয়েক সেকেন্ডে দেখা যাবে।")} disabled={busy}>প্রকাশ করুন</Btn></>}
        {!ro && a.status === "published" && can("article.edit.any") && <Btn kind="ghost" onClick={() => { setText(""); setModal("correction"); }}>সংশোধনী</Btn>}
        {a.status === "published" && can("article.delete") && <Btn kind="danger" onClick={() => { setText(""); setModal("unpublish"); }}>অপ্রকাশ</Btn>}
      </div>
      {lockErr && <div role="alert" className="bg-[#fff4d6] text-[#8a5a00] font-semibold rounded-md px-4 py-3 mb-4">🔒 {lockErr}। {"আপনি শুধু দেখতে পারবেন।"}</div>}
      {!meta.can_edit && !lockErr && <div role="alert" className="bg-[#fff4d6] text-[#8a5a00] font-semibold rounded-md px-4 py-3 mb-4">এই খবরটি সম্পাদনার অনুমতি আপনার নেই।</div>}

      <fieldset disabled={ro} className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_340px] items-start">
        <div className="flex flex-col gap-3 min-w-0">
          <input className="inp !text-[13px] !font-bold !text-danger" placeholder="কিকার / শিরোনামের ওপরের ছোট লেখা (ঐচ্ছিক)" value={a.kicker} onChange={(e) => set({ kicker: e.target.value })} />
          <textarea className="inp !text-[26px] !font-bold !leading-snug" rows={2} placeholder="শিরোনাম লিখুন" value={hl} onChange={(e) => set({ headline: e.target.value })} />
          <div className="text-xs text-ink3 -mt-2 text-right">{bnInt(hl.length)} / ২০০</div>
          <input className="inp" placeholder="উপশিরোনাম (ঐচ্ছিক)" value={a.subheadline} onChange={(e) => set({ subheadline: e.target.value })} />
          <textarea className="inp" rows={2} placeholder="সারসংক্ষেপ: এক থেকে দুই বাক্যে খবরের মূল কথা (প্রচ্ছদ ও শেয়ারে দেখায়)" value={a.summary} onChange={(e) => set({ summary: e.target.value })} />
          <RichText html={a.body_html} readOnly={ro} onChange={(html, json, w) => { body.current = { html, json }; setWords(w); setDirty(true); }} />

          {a.type === "live" && (
            <div className="card p-4">
              <div className="font-bold mb-2">লাইভ আপডেট</div>
              {can("live.manage") && (
                <div className="flex flex-col gap-2 mb-4 bg-bg rounded-md p-3">
                  <input className="inp" placeholder="আপডেটের শিরোনাম (ঐচ্ছিক)" value={liveForm.title} onChange={(e) => setLiveForm({ ...liveForm, title: e.target.value })} />
                  <textarea className="inp" rows={3} placeholder="নতুন আপডেট লিখুন…" value={liveForm.body} onChange={(e) => setLiveForm({ ...liveForm, body: e.target.value })} />
                  <div className="flex flex-wrap items-center gap-4">
                    <Toggle checked={liveForm.is_key} onChange={(v) => setLiveForm({ ...liveForm, is_key: v })} label="গুরুত্বপূর্ণ মুহূর্ত" />
                    <Toggle checked={liveForm.is_pinned} onChange={(v) => setLiveForm({ ...liveForm, is_pinned: v })} label="ওপরে পিন" />
                    <span className="flex-1" />
                    <Btn onClick={() => run(() => post(`/articles/${id}/live`, { title: liveForm.title, body_html: liveForm.body.split(/\n+/).filter(Boolean).map((p) => `<p>${p.replace(/[<>&]/g, (c) => ({ "<": "&lt;", ">": "&gt;", "&": "&amp;" }[c]!))}</p>`).join(""), is_key: liveForm.is_key, is_pinned: liveForm.is_pinned }), "আপডেট প্রকাশিত").then((r) => { if (r) { setLiveForm({ title: "", body: "", is_key: false, is_pinned: false }); get(`/articles/${id}/live`).then(setLive); } })}>আপডেট প্রকাশ করুন</Btn>
                  </div>
                </div>
              )}
              {live.map((l) => (
                <div key={l.id} className="border-t border-rule py-2 flex gap-3">
                  <div className="flex-1"><div className="text-xs text-ink3">{when(l.created_at)} · {l.author} {l.is_key && <Badge tone="red">গুরুত্বপূর্ণ</Badge>} {l.is_pinned && <Badge tone="blue">পিন</Badge>}</div>{l.title && <b>{l.title}</b>}<div className="text-sm" dangerouslySetInnerHTML={{ __html: l.body_html }} /></div>
                  {can("live.manage") && <button type="button" className="text-danger text-xl" aria-label="মুছুন" onClick={() => confirmAsk("আপডেটটি মুছবেন?") && run(() => del(`/articles/${id}/live/${l.id}`)).then(() => get(`/articles/${id}/live`).then(setLive))}>×</button>}
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="flex flex-col gap-3">
          <Box title="প্রকাশনা">
            <Field label="ধরন"><select className="inp" value={a.type} onChange={(e) => set({ type: e.target.value })}>{look.article_types.map((t: any) => <option key={t.value} value={t.value}>{t.label}</option>)}</select></Field>
            <Field label="প্রধান বিভাগ"><select className="inp" value={a.primary_section_id ?? ""} onChange={(e) => set({ primary_section_id: e.target.value ? Number(e.target.value) : null })}><option value="">(বাছুন)</option>{look.sections.map((s: any) => <option key={s.id} value={s.id}>{s.parent_id ? "↳ " : ""}{s.name}</option>)}</select></Field>
            <Field label="অতিরিক্ত বিভাগ" help="Ctrl চেপে একাধিক বাছুন"><select multiple className="inp h-[96px]" value={(a.section_ids || []).map(String)} onChange={(e) => set({ section_ids: Array.from(e.target.selectedOptions).map((o) => Number(o.value)) })}>{look.sections.filter((s: any) => s.id !== a.primary_section_id).map((s: any) => <option key={s.id} value={s.id}>{s.name}</option>)}</select></Field>
            <Field label="বাইলাইন"><input className="inp" placeholder="নিজস্ব প্রতিবেদক, ঢাকা" value={a.byline} onChange={(e) => set({ byline: e.target.value })} /></Field>
            <Field label="ডেটলাইন"><input className="inp" placeholder="ঢাকা" value={a.dateline} onChange={(e) => set({ dateline: e.target.value })} /></Field>
            <div className="flex flex-col gap-2 pt-1">
              {can("article.publish.breaking") && <Toggle checked={a.is_breaking} onChange={(v) => set({ is_breaking: v })} label="ব্রেকিং খবর" />}
              {can("article.publish.breaking") && !a.first_published_at && <Toggle checked={a.send_push} onChange={(v) => set({ send_push: v })} label="প্রকাশের সময় পুশ নোটিফিকেশন পাঠান" />}
              <Toggle checked={a.comments_enabled} onChange={(v) => set({ comments_enabled: v })} label="মন্তব্য চালু" />
              <Toggle checked={a.is_sponsored} onChange={(v) => set({ is_sponsored: v })} label="স্পনসর্ড কনটেন্ট" />
            </div>
          </Box>
          {look.ai_helpers && !ro && (
            <Box title="✦ এআই সহকারী" open={false}>
              <AiPanel headline={hl} getText={() => (body.current.html || "").replace(/<[^>]+>/g, " ").replace(/&nbsp;/g, " ").replace(/\s+/g, " ").trim()}
                onApply={(patch, note) => { if (patch.__context) set({ transparency: { ...a.transparency, context: patch.__context } }); else set(patch); toast("ok", note); }}
                onTag={async (t) => {
                  if (t.id) { if (!a.tag_ids.includes(t.id)) set({ tag_ids: [...a.tag_ids, t.id] }); return; }
                  if (!can("tag.manage")) return toast("err", "নতুন ট্যাগ তৈরির অনুমতি নেই");
                  const made = await run(() => post("/tags", { name: t.name, kind: "tag" }));
                  if (made?.id) { setTags((x) => [...x, made]); set({ tag_ids: [...a.tag_ids, made.id] }); }
                }} />
            </Box>
          )}
          <Box title="প্রধান ছবি ও মিডিয়া">
            <MediaInput value={a.featured_media_id} previewKey={a.featured_image?.key} onChange={(mid, m) => set({ featured_media_id: mid, featured_image: m || null })} />
            {a.featured_image && !a.featured_image.credit && <p className="text-xs text-danger font-semibold">এই ছবির ক্রেডিট নেই। প্রকাশের আগে মিডিয়া লাইব্রেরিতে ক্রেডিট দিন।</p>}
            {(a.type === "video" || a.video_url) && <Field label="ভিডিও লিংক (ইউটিউব / ফেসবুক)"><input className="inp" value={a.video_url} onChange={(e) => set({ video_url: e.target.value })} /></Field>}
            {a.type === "video" && <Toggle checked={!!a.transparency?.is_short} onChange={(v) => set({ transparency: { ...a.transparency, is_short: v } })} label="শর্টস (খাড়া ছোট ভিডিও)" />}
            {a.type === "podcast" && <Field label="অডিও ফাইল"><MediaInput kind="audio" value={a.audio_media_id} onChange={(mid) => set({ audio_media_id: mid })} /></Field>}
            {(a.type === "photo" || gallery.length > 0) && (
              <div>
                <div className="text-[13px] font-semibold text-ink2 mb-1">গ্যালারি ({bnInt(gallery.length)})</div>
                <div className="grid grid-cols-4 gap-1.5">
                  {gallery.map((m) => <button type="button" key={m.id} title="সরাতে ক্লিক করুন" onClick={() => set({ gallery: gallery.filter((x) => x.id !== m.id), gallery_media_ids: a.gallery_media_ids.filter((x: number) => x !== m.id) })}><img src={thumb(m.key, 120, 90)} alt="" className="rounded w-full" /></button>)}
                </div>
                <Btn kind="ghost" small className="mt-2" onClick={() => setModal("gallery")}>+ ছবি যোগ করুন</Btn>
              </div>
            )}
          </Box>
          <Box title="ট্যাগ ও এলাকা">
            <div className="flex flex-wrap gap-1.5">
              {a.tag_ids.map((tid: number) => { const t = tags.find((x) => x.id === tid); return <button type="button" key={tid} onClick={() => set({ tag_ids: a.tag_ids.filter((x: number) => x !== tid) })} className="bg-g50 text-brand rounded-full px-3 py-0.5 text-[13px] font-semibold">{t?.name || tid} ×</button>; })}
            </div>
            <div className="relative">
              <input className="inp" placeholder="ট্যাগ / বিষয় / ঘটনা খুঁজুন বা নতুন লিখুন" value={tagQ} onChange={(e) => setTagQ(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); tagHits[0] ? (set({ tag_ids: [...a.tag_ids, tagHits[0].id] }), setTagQ("")) : addTag(); } }} />
              {tagQ.trim() && (
                <div className="absolute z-10 left-0 right-0 bg-white border border-rule rounded-md shadow-lg mt-1">
                  {tagHits.map((t) => <button type="button" key={t.id} className="block w-full text-left px-3 py-1.5 text-sm hover:bg-g50" onClick={() => { set({ tag_ids: [...a.tag_ids, t.id] }); setTagQ(""); }}>{t.name} {t.kind !== "tag" && <Badge tone="blue">{t.kind === "event" ? "ঘটনা" : "বিষয়"}</Badge>}</button>)}
                  {can("tag.manage") && !tags.some((t) => t.name === tagQ.trim()) && <button type="button" className="block w-full text-left px-3 py-1.5 text-sm text-accent font-semibold hover:bg-g50" onClick={addTag}>+ “{tagQ.trim()}” নতুন ট্যাগ</button>}
                </div>
              )}
            </div>
            <div className="text-[13px] font-semibold text-ink2 mt-1">খবরের এলাকা (আমার জেলা ফিডের জন্য)</div>
            {locs.map((l, i) => (
              <div key={i} className="flex gap-1.5">
                <select className="inp !px-2" value={l.division_id ?? ""} onChange={(e) => setLoc(i, { division_id: Number(e.target.value) || null, district_id: null, upazila_id: null })}><option value="">বিভাগ</option>{look.loc.divisions.map((d: any) => <option key={d.id} value={d.id}>{d.name_bn}</option>)}</select>
                <select className="inp !px-2" value={l.district_id ?? ""} onChange={(e) => setLoc(i, { district_id: Number(e.target.value) || null, upazila_id: null })}><option value="">জেলা</option>{look.loc.districts.filter((d: any) => d.division_id === l.division_id).map((d: any) => <option key={d.id} value={d.id}>{d.name_bn}</option>)}</select>
                <select className="inp !px-2" value={l.upazila_id ?? ""} onChange={(e) => setLoc(i, { upazila_id: Number(e.target.value) || null })}><option value="">উপজেলা</option>{look.loc.upazilas.filter((u: any) => u.district_id === l.district_id).map((u: any) => <option key={u.id} value={u.id}>{u.name_bn}</option>)}</select>
                <button type="button" className="text-danger text-xl" aria-label="সরান" onClick={() => set({ locations: locs.filter((_, j) => j !== i) })}>×</button>
              </div>
            ))}
            <Btn kind="ghost" small className="self-start" onClick={() => set({ locations: [...locs, { division_id: null, district_id: null, upazila_id: null }] })}>+ এলাকা যোগ করুন</Btn>
          </Box>
          <Box title="এই প্রতিবেদন সম্পর্কে" open={false}>
            <Field label="প্রতিবেদনের ধরন"><select className="inp" value={a.report_type} onChange={(e) => set({ report_type: e.target.value })}><option value="">(নেই)</option>{look.report_types.map((t: string) => <option key={t}>{t}</option>)}</select></Field>
            <Field label="প্রেক্ষাপট বক্স (প্রতি লাইনে একটি পয়েন্ট)" help="খবরের শুরুতে পাঠককে দেখানো হয়। খালি রাখলে বক্স দেখাবে না।"><textarea className="inp" rows={3} value={(a.transparency?.context || []).join("\n")} onChange={(e) => set({ transparency: { ...a.transparency, context: e.target.value.split("\n") } })} /></Field>
            <Field label="তথ্যের উৎস (পাঠককে দেখানো হবে)"><textarea className="inp" rows={2} value={a.transparency?.sources || ""} onChange={(e) => set({ transparency: { ...a.transparency, sources: e.target.value } })} /></Field>
          </Box>
          <Box title="SEO ও শেয়ার" open={false}>
            <Field label="ঠিকানা (slug)"><input className="inp font-mono text-[13px]" value={a.slug} onChange={(e) => { slugTouched.current = true; set({ slug: e.target.value }); }} /></Field>
            <Field label="SEO শিরোনাম" help="খালি রাখলে মূল শিরোনাম"><input className="inp" value={a.seo_title} onChange={(e) => set({ seo_title: e.target.value })} /></Field>
            <Field label="SEO বিবরণ" help="খালি রাখলে সারসংক্ষেপ"><textarea className="inp" rows={2} value={a.seo_desc} onChange={(e) => set({ seo_desc: e.target.value })} /></Field>
            <Field label="সোশ্যাল শিরোনাম"><input className="inp" value={a.social_title} onChange={(e) => set({ social_title: e.target.value })} /></Field>
          </Box>
          {meta.corrections.length > 0 && <Box title="সংশোধনীর ইতিহাস">{meta.corrections.map((c: any, i: number) => <p key={i} className="text-sm"><span className="text-ink3">{when(c.created_at)}:</span> {c.note}</p>)}</Box>}
          {can("article.delete") && a.status !== "published" && <Btn kind="ghost" className="self-start !text-danger" onClick={() => confirmAsk("খবরটি ট্র্যাশে পাঠাবেন?") && run(() => del(`/articles/${id}`), "ট্র্যাশে পাঠানো হয়েছে").then((r) => r && router.push("/articles"))}>ট্র্যাশে পাঠান</Btn>}
        </div>
      </fieldset>

      {modal === "schedule" && (
        <Modal title="প্রকাশের সময় নির্ধারণ" onClose={() => setModal("")} footer={<><Btn kind="ghost" onClick={() => setModal("")}>বাতিল</Btn><Btn disabled={!text || busy} onClick={() => act(() => post(`/articles/${id}/publish`, { scheduled_at: fromLocal(text) }), "সময় নির্ধারণ হয়েছে")}>নির্ধারণ করুন</Btn></>}>
          <Field label="কখন প্রকাশ হবে (আপনার ডিভাইসের সময়)"><input className="inp" type="datetime-local" min={toLocal(new Date().toISOString())} value={text} onChange={(e) => setText(e.target.value)} /></Field>
        </Modal>
      )}
      {modal === "unpublish" && (
        <Modal title="খবর অপ্রকাশ করুন" onClose={() => setModal("")} footer={<><Btn kind="ghost" onClick={() => setModal("")}>বাতিল</Btn><Btn kind="danger" disabled={!text.trim() || busy} onClick={() => act(() => post(`/articles/${id}/unpublish`, { reason: text }), "খবরটি সাইট থেকে সরানো হয়েছে")}>অপ্রকাশ করুন</Btn></>}>
          <Field label="কারণ লিখুন (অডিট লগে থাকবে)"><textarea className="inp" rows={3} value={text} onChange={(e) => setText(e.target.value)} autoFocus /></Field>
        </Modal>
      )}
      {modal === "correction" && (
        <Modal title="সংশোধনী যোগ করুন" onClose={() => setModal("")} footer={<><Btn kind="ghost" onClick={() => setModal("")}>বাতিল</Btn><Btn disabled={!text.trim() || busy} onClick={() => act(() => post(`/articles/${id}/corrections`, { note: text }), "সংশোধনী যোগ হয়েছে")}>যোগ করুন</Btn></>}>
          <Field label="কী সংশোধন করা হলো (পাঠক খবরের নিচে দেখবেন)"><textarea className="inp" rows={3} value={text} onChange={(e) => setText(e.target.value)} autoFocus /></Field>
        </Modal>
      )}
      {modal === "revisions" && (
        <Modal title="সংস্করণের ইতিহাস" onClose={() => setModal("")}>
          {!revs.length && <p className="text-ink3 py-6 text-center">এখনো কোনো সংস্করণ নেই।</p>}
          {revs.map((r) => (
            <div key={r.id} className="flex items-center gap-3 py-2 border-b border-rule">
              <div className="flex-1 min-w-0"><div className="font-semibold text-sm truncate">{r.headline}</div><div className="text-xs text-ink3">{when(r.created_at)} · {r.editor}{r.note ? ` · ${r.note}` : ""}</div></div>
              {!ro && <Btn kind="ghost" small onClick={() => confirmAsk("এই সংস্করণে ফিরে যাবেন? বর্তমান লেখাও ইতিহাসে থেকে যাবে।") && run(() => post(`/articles/${id}/revisions/${r.id}/restore`), "সংস্করণ ফেরানো হয়েছে").then((x) => { if (x) { setModal(""); location.reload(); } })}>ফিরিয়ে আনুন</Btn>}
            </div>
          ))}
        </Modal>
      )}
      {modal === "gallery" && <MediaPicker onClose={() => setModal("")} onPick={(m) => { if (!gallery.some((x) => x.id === m.id)) set({ gallery: [...gallery, m], gallery_media_ids: [...(a.gallery_media_ids || []), m.id] }); setModal(""); }} />}
    </>
  );
}
