"use client";
import { useState } from "react";
import { bnInt, get, put, when } from "@/lib/api";
import { Badge, Btn, confirmAsk, Loading, PageHead, Table, useAction, useLoad } from "@/components/ui";
import { useMe } from "@/components/Shell";

export default function Readers() {
  const { can } = useMe();
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [d, reload] = useLoad(() => get("/readers?page=" + page + "&q=" + encodeURIComponent(q)), [page, q]);
  const { run } = useAction();
  if (!d) return <Loading />;
  return (
    <>
      <PageHead title="পাঠক অ্যাকাউন্ট" sub={"সাইটে নিবন্ধিত পাঠক: মোট " + bnInt(d.total) + " জন"}>
        <div data-latin="1"><input className="inp !w-[240px]" placeholder="নাম বা ইমেইল খুঁজুন" value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} aria-label="খুঁজুন" /></div>
      </PageHead>
      <Table rows={d.items} rowKey={(r: any) => r.id} cols={[
        { head: "নাম", cell: (r: any) => <><b>{r.name}</b> {r.google && <Badge tone="blue">Google</Badge>}</> },
        { head: "ইমেইল", cell: (r: any) => r.email },
        { head: "জেলা", cell: (r: any) => r.district || "–" },
        { head: "মন্তব্য", cell: (r: any) => bnInt(r.comments) },
        { head: "সংরক্ষিত", cell: (r: any) => bnInt(r.saved) },
        { head: "যোগ দিয়েছেন", cell: (r: any) => when(r.created_at) },
        { head: "অবস্থা", cell: (r: any) => (r.is_active ? <Badge tone="green">সক্রিয়</Badge> : <Badge tone="red">বন্ধ</Badge>) },
        { head: "", cell: (r: any) => can("user.manage") && (
          <Btn kind="ghost" small onClick={() => (r.is_active ? confirmAsk("এই পাঠকের অ্যাকাউন্ট বন্ধ করবেন? তিনি আর লগইন করতে পারবেন না।") : true) && run(() => put("/readers/" + r.id, { is_active: !r.is_active }), r.is_active ? "অ্যাকাউন্ট বন্ধ করা হয়েছে" : "অ্যাকাউন্ট চালু করা হয়েছে").then(reload)}>{r.is_active ? "বন্ধ করুন" : "চালু করুন"}</Btn>
        ) },
      ]} />
      <div className="flex justify-center gap-2 mt-4">
        {page > 1 && <Btn kind="ghost" small onClick={() => setPage(page - 1)}>‹ আগের</Btn>}
        {d.has_more && <Btn kind="ghost" small onClick={() => setPage(page + 1)}>পরের ›</Btn>}
      </div>
    </>
  );
}
