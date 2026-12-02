"use client";
import { useState } from "react";
import { del, fromLocal, get, post, put, toLocal } from "@/lib/api";
import { Btn, confirmAsk, Field, Loading, Modal, PageHead, Table, Toggle, useAction, useLoad } from "@/components/ui";
import { MediaInput } from "@/components/Media";

export type FieldDef = {
  key: string; label: string; help?: string; wide?: boolean;
  type?: "text" | "textarea" | "html" | "number" | "bool" | "select" | "datetime" | "media" | "password" | "color";
  options?: { value: string | number; label: string }[] | ((ctx: any) => { value: string | number; label: string }[]);
  nullable?: boolean; // select: empty → null
  show?: (row: any) => boolean;
  previewKey?: string; // media: row key holding the object key
};

export function FormFields({ fields, value, set, ctx }: { fields: FieldDef[]; value: any; set: (patch: any) => void; ctx?: any }) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {fields.filter((f) => !f.show || f.show(value)).map((f) => {
        const v = value[f.key];
        const on = (x: any) => set({ [f.key]: x });
        const wide = f.wide || f.type === "textarea" || f.type === "html";
        let input: React.ReactNode;
        switch (f.type) {
          case "textarea": input = <textarea className="inp min-h-[90px]" value={v ?? ""} onChange={(e) => on(e.target.value)} />; break;
          case "html": input = <textarea className="inp min-h-[220px] font-mono text-[13px]" dir="ltr" value={v ?? ""} onChange={(e) => on(e.target.value)} />; break;
          case "number": input = <input className="inp" type="number" value={v ?? 0} onChange={(e) => on(Number(e.target.value))} />; break;
          case "bool": return <div key={f.key} className="flex items-end pb-2"><Toggle checked={!!v} onChange={on} label={f.label} /></div>;
          case "select": {
            const opts = typeof f.options === "function" ? f.options(ctx) : f.options || [];
            const num = typeof opts[0]?.value === "number";
            input = (
              <select className="inp" value={v ?? ""} onChange={(e) => on(e.target.value === "" ? (f.nullable ? null : "") : num ? Number(e.target.value) : e.target.value)}>
                {f.nullable && <option value="">(কোনোটি নয়)</option>}
                {opts.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
              </select>
            );
            break;
          }
          case "datetime": input = <input className="inp" type="datetime-local" value={toLocal(v)} onChange={(e) => on(fromLocal(e.target.value))} />; break;
          case "media": input = <MediaInput value={v} onChange={on} previewKey={f.previewKey ? value[f.previewKey] : undefined} />; break;
          case "password": input = <input className="inp" type="password" autoComplete="new-password" value={v ?? ""} onChange={(e) => on(e.target.value)} />; break;
          case "color": input = <div className="flex gap-2"><input type="color" value={v || "#078a3b"} onChange={(e) => on(e.target.value)} className="h-[38px] w-12 rounded border border-rule" /><input className="inp" value={v ?? ""} onChange={(e) => on(e.target.value)} /></div>; break;
          default: input = <input className="inp" value={v ?? ""} onChange={(e) => on(e.target.value)} />;
        }
        // Addresses, codes and e-mail are always typed in Latin, even with Avro on.
        const latin = ["html", "number", "password", "datetime", "color"].includes(f.type || "") || /slug|email|url|html/.test(f.key);
        return <div key={f.key} data-latin={latin ? "1" : undefined} className={wide ? "sm:col-span-2" : ""}><Field label={f.label} help={f.help}>{input}</Field></div>;
      })}
    </div>
  );
}

/** List + create/edit modal + delete, driven by a field list. Covers the simple CMS screens. */
export function Crud<T extends { id: number }>({ title, sub, path, fields, cols, blank, pick, ctxLoader, canDelete = true, extra, addLabel = "+ নতুন", toBody }: {
  title: string; sub?: string; path: string; fields: FieldDef[];
  cols: { head: string; cell: (r: T, ctx: any) => React.ReactNode; className?: string }[];
  blank: Partial<T>; pick?: (data: any) => T[]; ctxLoader?: () => Promise<any>; canDelete?: boolean;
  extra?: (r: T, reload: () => void) => React.ReactNode; addLabel?: string; toBody?: (row: any) => any;
}) {
  const [data, reload] = useLoad(() => get(path));
  const [ctx] = useLoad(() => (ctxLoader ? ctxLoader() : Promise.resolve({})));
  const [edit, setEdit] = useState<any | null>(null);
  const { run, busy } = useAction();
  if (!data || !ctx) return <Loading />;
  const rows: T[] = pick ? pick(data) : (data as T[]);
  const save = () => run(async () => {
    const body = toBody ? toBody(edit) : edit;
    if (edit.id) await put(`${path}/${edit.id}`, body); else await post(path, body);
    setEdit(null); reload();
  }, "সংরক্ষণ হয়েছে");
  return (
    <>
      <PageHead title={title} sub={sub}><Btn onClick={() => setEdit({ ...blank })}>{addLabel}</Btn></PageHead>
      <Table rows={rows} rowKey={(r) => r.id} cols={[
        ...cols.map((c) => ({ ...c, cell: (r: T) => c.cell(r, ctx) })),
        { head: "", className: "text-right whitespace-nowrap", cell: (r: T) => (
          <span className="inline-flex gap-1.5">
            {extra?.(r, reload)}
            <Btn kind="soft" small onClick={() => setEdit({ ...r })}>সম্পাদনা</Btn>
            {canDelete && <Btn kind="ghost" small onClick={() => confirmAsk("মুছে ফেলবেন? এটি ফেরানো যাবে না।") && run(() => del(`${path}/${r.id}`), "মুছে ফেলা হয়েছে").then(reload)}>মুছুন</Btn>}
          </span>
        ) },
      ]} />
      {edit && (
        <Modal title={edit.id ? "সম্পাদনা" : "নতুন যোগ করুন"} onClose={() => setEdit(null)} wide={fields.length > 6}
          footer={<><Btn kind="ghost" onClick={() => setEdit(null)}>বাতিল</Btn><Btn onClick={save} disabled={busy}>{busy ? "সংরক্ষণ হচ্ছে…" : "সংরক্ষণ করুন"}</Btn></>}>
          <FormFields fields={fields} value={edit} set={(p) => setEdit((e: any) => ({ ...e, ...p }))} ctx={ctx} />
        </Modal>
      )}
    </>
  );
}
