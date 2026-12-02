"use client";
import Link from "next/link";
import { useState } from "react";
import { bnInt, get, post, when } from "@/lib/api";
import { Badge, Btn, confirmAsk, Field, Loading, PageHead, Table, useAction, useLoad } from "@/components/ui";

export default function Push() {
  const [d, reload] = useLoad(() => get("/push"));
  const [f, setF] = useState({ title: "", body: "", url: "/" });
  const { run, busy } = useAction();
  if (!d) return <Loading />;
  const ready = d.enabled && d.has_keys;
  const send = async () => {
    if (!confirmAsk(bnInt(d.subscribers) + " জন সাবস্ক্রাইবারের কাছে এখনই নোটিফিকেশন যাবে। পাঠাবেন?")) return;
    const r = await run(() => post("/push/send", f), "নোটিফিকেশন পাঠানো হচ্ছে");
    if (r) { setF({ title: "", body: "", url: "/" }); setTimeout(reload, 4000); }
  };
  return (
    <>
      <PageHead title="পুশ নোটিফিকেশন" sub="পাঠকের ব্রাউজারে সরাসরি খবর পাঠান। খবর প্রকাশের সময় “পুশ পাঠান” চালু রাখলে নিজে থেকেই যায়।" />
      {!ready && (
        <div role="alert" className="bg-[#fff4d6] text-[#8a5a00] font-semibold rounded-md px-4 py-3 mb-4">
          ওয়েব পুশ এখনো চালু নয়। <Link href="/settings" className="underline">সেটিংস → ওয়েব পুশ</Link> থেকে VAPID কী তৈরি করে “ওয়েব পুশ চালু” করুন।
        </div>
      )}
      <div className="grid lg:grid-cols-[1fr_300px] gap-4 items-start">
        <div className="card p-5 flex flex-col gap-3">
          <Field label="শিরোনাম"><input className="inp" maxLength={80} value={f.title} onChange={(e) => setF({ ...f, title: e.target.value })} /></Field>
          <Field label="বিস্তারিত (ঐচ্ছিক)"><textarea className="inp" rows={2} maxLength={160} value={f.body} onChange={(e) => setF({ ...f, body: e.target.value })} /></Field>
          <div data-latin="1"><Field label="ক্লিক করলে যে পাতায় যাবে" help="যেমন: /national/123/slug অথবা /"><input className="inp font-mono" value={f.url} onChange={(e) => setF({ ...f, url: e.target.value })} /></Field></div>
          <Btn className="self-start" disabled={!ready || busy || !f.title.trim()} onClick={send}>এখনই পাঠান</Btn>
        </div>
        <div className="card p-5">
          <div className="text-ink2 text-sm font-semibold">সাবস্ক্রাইবার</div>
          <div className="text-[30px] font-bold text-brand leading-tight">{bnInt(d.subscribers)}</div>
          <div className="mt-2">{ready ? <Badge tone="green">চালু</Badge> : <Badge tone="amber">বন্ধ</Badge>}</div>
        </div>
      </div>
      <h2 className="font-bold text-lg mt-6 mb-2">পাঠানো নোটিফিকেশন</h2>
      <Table rows={d.log} rowKey={(r: any) => r.id} cols={[
        { head: "শিরোনাম", cell: (r: any) => <b>{r.title}</b> },
        { head: "লিংক", cell: (r: any) => <span className="font-mono text-xs">{r.url}</span> },
        { head: "পৌঁছেছে", cell: (r: any) => bnInt(r.sent) },
        { head: "ব্যর্থ", cell: (r: any) => bnInt(r.failed) },
        { head: "পাঠিয়েছেন", cell: (r: any) => r.by },
        { head: "সময়", cell: (r: any) => when(r.created_at) },
      ]} />
    </>
  );
}
