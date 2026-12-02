"use client";
import { useState } from "react";
import { bn, get, when } from "@/lib/api";
import { Btn, Loading, PageHead, Table, useLoad } from "@/components/ui";

export default function Audit() {
  const [page, setPage] = useState(1);
  const [d] = useLoad(() => get(`/audit?page=${page}`), [page]);
  return (
    <>
      <PageHead title="অডিট লগ" sub="কে কখন কী করেছেন তার স্থায়ী রেকর্ড। গোপন কি বা পাসওয়ার্ড কখনো লগে লেখা হয় না।" />
      {!d ? <Loading /> : <Table rows={d} rowKey={(r: any) => r.id} cols={[
        { head: "সময়", cell: (r: any) => <span className="whitespace-nowrap">{when(r.created_at)}</span> },
        { head: "ব্যবহারকারী", cell: (r: any) => <b>{r.user}</b> },
        { head: "কাজ", cell: (r: any) => <code className="text-[13px]">{r.action}</code> },
        { head: "বিষয়", cell: (r: any) => `${r.entity}${r.entity_id ? " #" + r.entity_id : ""}` },
        { head: "IP", cell: (r: any) => <span className="text-ink3">{r.ip}</span> },
      ]} />}
      <div className="flex justify-center gap-2 mt-4">
        <Btn kind="ghost" disabled={page <= 1} onClick={() => setPage(page - 1)}>‹ আগের</Btn>
        <span className="px-3 py-2 text-sm">পাতা {bn(page)}</span>
        <Btn kind="ghost" disabled={!d || d.length < 50} onClick={() => setPage(page + 1)}>পরের ›</Btn>
      </div>
    </>
  );
}
