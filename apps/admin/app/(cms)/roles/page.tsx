"use client";
import { useState } from "react";
import { bnInt, get, post, put } from "@/lib/api";
import { Badge, Btn, Field, Loading, Modal, PageHead, Table, Toggle, useAction, useLoad } from "@/components/ui";

export default function Roles() {
  const [d, reload] = useLoad(() => get("/roles"));
  const [edit, setEdit] = useState<any | null>(null);
  const { run, busy } = useAction();
  if (!d) return <Loading />;
  const groups: Record<string, any[]> = {};
  for (const p of d.permissions) (groups[p.group] ||= []).push(p);
  const toggle = (k: string) => setEdit((e: any) => ({ ...e, permissions: e.permissions.includes(k) ? e.permissions.filter((x: string) => x !== k) : [...e.permissions, k] }));
  const save = () => run(async () => { if (edit.id) await put(`/roles/${edit.id}`, edit); else await post("/roles", edit); setEdit(null); reload(); }, "ভূমিকা সংরক্ষণ হয়েছে");
  return (
    <>
      <PageHead title="ভূমিকা ও অনুমতি" sub="কে কী করতে পারবেন তা এখানে ঠিক করুন। সুপার অ্যাডমিনের অনুমতি বদলানো যায় না।">
        <Btn onClick={() => setEdit({ name: "", key: "", permissions: [], require_2fa: false })}>+ নতুন ভূমিকা</Btn>
      </PageHead>
      <Table rows={d.roles} rowKey={(r: any) => r.id} cols={[
        { head: "ভূমিকা", cell: (r: any) => <b>{r.name}</b> },
        { head: "অনুমতি", cell: (r: any) => `${bnInt(r.permissions.length)} / ${bnInt(d.permissions.length)}` },
        { head: "২-ধাপ যাচাই", cell: (r: any) => (r.require_2fa ? <Badge tone="green">বাধ্যতামূলক</Badge> : <Badge>ঐচ্ছিক</Badge>) },
        { head: "ব্যবহারকারী", cell: (r: any) => bnInt(r.users) },
        { head: "", className: "text-right", cell: (r: any) => r.key !== "super_admin" && <Btn kind="soft" small onClick={() => setEdit({ ...r })}>সম্পাদনা</Btn> },
      ]} />
      {edit && (
        <Modal title={edit.id ? `ভূমিকা: ${edit.name}` : "নতুন ভূমিকা"} wide onClose={() => setEdit(null)} footer={<><Btn kind="ghost" onClick={() => setEdit(null)}>বাতিল</Btn><Btn onClick={save} disabled={busy}>সংরক্ষণ করুন</Btn></>}>
          <div className="grid sm:grid-cols-3 gap-4 mb-5">
            <Field label="নাম"><input className="inp" value={edit.name} onChange={(e) => setEdit({ ...edit, name: e.target.value })} /></Field>
            <Field label="কি (ইংরেজি)"><input className="inp" value={edit.key} disabled={!!edit.is_system} onChange={(e) => setEdit({ ...edit, key: e.target.value })} /></Field>
            <div className="flex items-end pb-2"><Toggle checked={edit.require_2fa} onChange={(v) => setEdit({ ...edit, require_2fa: v })} label="২-ধাপ যাচাই বাধ্যতামূলক" /></div>
          </div>
          <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-5">
            {Object.entries(groups).map(([g, list]) => (
              <fieldset key={g}>
                <legend className="font-bold text-brand mb-1.5">{g}</legend>
                {list.map((p) => (
                  <label key={p.key} className="flex items-center gap-2 py-1 text-sm cursor-pointer">
                    <input type="checkbox" className="w-4 h-4 accent-[#078a3b]" checked={edit.permissions.includes(p.key)} onChange={() => toggle(p.key)} />{p.label}
                  </label>
                ))}
              </fieldset>
            ))}
          </div>
        </Modal>
      )}
    </>
  );
}
