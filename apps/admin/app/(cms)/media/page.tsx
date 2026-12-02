"use client";
import { useState } from "react";
import { bn, del, put, thumb } from "@/lib/api";
import { Btn, confirmAsk, Field, Modal, PageHead, useAction } from "@/components/ui";
import { MediaGrid, type MediaItem, Uploader, useMediaList } from "@/components/Media";
import { useMe } from "@/components/Shell";

export default function MediaPage() {
  const lib = useMediaList("");
  const { can } = useMe();
  const [edit, setEdit] = useState<MediaItem | null>(null);
  const { run, busy } = useAction();
  const set = (p: Partial<MediaItem>) => setEdit((e) => e && { ...e, ...p });
  return (
    <>
      <PageHead title="মিডিয়া লাইব্রেরি" sub="ছবি, ভিডিও, অডিও ও PDF। ছবিতে ক্লিক করে ক্যাপশন, ক্রেডিট ও ফোকাস বিন্দু ঠিক করুন।">
        {can("media.upload") && <Uploader onDone={() => lib.reload()} />}
      </PageHead>
      <input className="inp !w-[280px] mb-4" placeholder="ক্যাপশন, ক্রেডিট বা নাম দিয়ে খুঁজুন…" value={lib.q} onChange={(e) => lib.setQ(e.target.value)} />
      <MediaGrid items={lib.items} onPick={setEdit} />
      {lib.more && <div className="text-center mt-5"><Btn kind="ghost" onClick={lib.next}>আরও দেখুন</Btn></div>}
      {edit && (
        <Modal title="মিডিয়া বিস্তারিত" wide onClose={() => setEdit(null)} footer={<>
          {can("media.manage") && <Btn kind="danger" onClick={() => confirmAsk("ফাইলটি মুছে ফেলবেন?") && run(() => del(`/media/${edit.id}`), "মুছে ফেলা হয়েছে").then(() => { setEdit(null); lib.reload(); })}>মুছুন</Btn>}
          <span className="flex-1" />
          <Btn kind="ghost" onClick={() => setEdit(null)}>বাতিল</Btn>
          <Btn disabled={busy} onClick={() => run(() => put(`/media/${edit.id}`, edit), "সংরক্ষণ হয়েছে").then(() => { setEdit(null); lib.reload(); })}>সংরক্ষণ করুন</Btn>
        </>}>
          <div className="grid md:grid-cols-2 gap-5">
            <div>
              {edit.kind === "image" ? (
                <div className="relative cursor-crosshair select-none" title="ফোকাস বিন্দু ঠিক করতে ছবিতে ক্লিক করুন"
                  onClick={(e) => { const r = e.currentTarget.getBoundingClientRect(); set({ fx: +((e.clientX - r.left) / r.width).toFixed(3), fy: +((e.clientY - r.top) / r.height).toFixed(3) }); }}>
                  <img src={`/media/${edit.key}`} alt="" className="w-full rounded border border-rule" />
                  <span className="absolute w-5 h-5 -ml-2.5 -mt-2.5 rounded-full border-2 border-white bg-danger shadow" style={{ left: `${edit.fx * 100}%`, top: `${edit.fy * 100}%` }} />
                </div>
              ) : <a href={`/media/${edit.key}`} target="_blank" rel="noopener" className="text-accent font-semibold underline">ফাইল খুলুন ↗</a>}
              <p className="text-xs text-ink3 mt-2">{edit.mime} · {bn(Math.round(edit.size / 1024))} KB{edit.w ? ` · ${bn(edit.w)}×${bn(edit.h)}` : ""} · লাল বিন্দু = কাটার সময় যে অংশ রাখা হবে</p>
              {edit.kind === "image" && <div className="flex gap-2 mt-3"><img src={thumb(edit.key, 160, 90, edit.fx, edit.fy)} alt="" className="rounded border border-rule" /><img src={thumb(edit.key, 90, 90, edit.fx, edit.fy)} alt="" className="rounded border border-rule" /></div>}
            </div>
            <div className="flex flex-col gap-3">
              <Field label="শিরোনাম"><input className="inp" value={edit.title} onChange={(e) => set({ title: e.target.value })} /></Field>
              <Field label="ক্যাপশন"><textarea className="inp" value={edit.caption} onChange={(e) => set({ caption: e.target.value })} /></Field>
              <Field label="ক্রেডিট"><input className="inp" value={edit.credit} onChange={(e) => set({ credit: e.target.value })} /></Field>
              <Field label="Alt লেখা" help="দৃষ্টিপ্রতিবন্ধী পাঠক ও গুগলের জন্য ছবির বর্ণনা"><input className="inp" value={edit.alt} onChange={(e) => set({ alt: e.target.value })} /></Field>
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}
