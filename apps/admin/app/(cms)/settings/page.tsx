"use client";
import { useMemo, useState } from "react";
import { get, post, put } from "@/lib/api";
import { Badge, Btn, confirmAsk, Field, Loading, PageHead, Toggle, useAction, useLoad, useToast } from "@/components/ui";
import { MediaInput } from "@/components/Media";

type F = { key: string; label: string; type: string; help?: string; default?: any; options?: { value: string; label: string }[]; public: boolean };
type G = { key: string; title: string; description: string; fields: F[] };
// Groups that have a "test connection" button, and the API service name it calls.
const TESTS: Record<string, { service: string; label: string }> = { ai: { service: "openai", label: "OpenAI সংযোগ পরীক্ষা" }, cloudflare: { service: "cloudflare", label: "Cloudflare সংযোগ পরীক্ষা" }, widgets: { service: "weather", label: "আবহাওয়া API পরীক্ষা" }, email: { service: "smtp", label: "নিজের ঠিকানায় পরীক্ষামূলক ইমেইল পাঠান" } };

const usd = (n: number, digits = 2) => "$" + n.toFixed(digits);

function AiUsage() {
  const [u] = useLoad(() => get("/ai/usage"));
  if (!u) return null;
  const pct = u.cap_usd > 0 ? Math.min(100, (u.spent_usd / u.cap_usd) * 100) : 0;
  return (
    <div className="mt-6 pt-4 border-t border-rule">
      <div className="font-bold mb-1">এ মাসের এআই খরচ</div>
      <div className="text-sm text-ink2 mb-2">{usd(u.spent_usd)} / {usd(u.cap_usd)} {pct >= 100 && <Badge tone="red">সীমা শেষ, এআই বন্ধ</Badge>}</div>
      <div className="h-2 bg-bg rounded overflow-hidden max-w-[420px]"><div className={pct >= 80 ? "h-full bg-danger" : "h-full bg-accent"} style={{ width: pct + "%" }} /></div>
      {u.by_feature.length > 0 && <div className="text-xs text-ink3 mt-2">{u.by_feature.map((f: any) => f.feature + ": " + f.calls + " বার, " + usd(f.cost_usd, 3)).join(" · ")}</div>}
    </div>
  );
}

function SecretInput({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const saved = typeof value === "string" && value.startsWith("••••");
  const [editing, setEditing] = useState(false);
  if (saved && !editing) {
    return (
      <div className="flex items-center gap-2">
        <code className="inp !w-auto flex-1 bg-bg text-ink2">{value}</code>
        <Badge tone="green">সংরক্ষিত</Badge>
        <Btn kind="ghost" small onClick={() => { setEditing(true); onChange(""); }}>বদলান</Btn>
      </div>
    );
  }
  return <input className="inp font-mono" type="password" autoComplete="off" placeholder="কি এখানে পেস্ট করুন" value={saved ? "" : value || ""} onChange={(e) => onChange(e.target.value)} />;
}

export default function Settings() {
  const [d, , setD] = useLoad(() => get<{ schema: G[]; values: Record<string, any> }>("/settings"));
  const [tab, setTab] = useState("general");
  const [draft, setDraft] = useState<Record<string, any>>({});
  const [testMsg, setTestMsg] = useState<{ ok: boolean; message: string } | null>(null);
  const { run, busy } = useAction();
  const toast = useToast();
  const dirty = useMemo(() => Object.keys(draft).length, [draft]);
  if (!d) return <Loading />;
  const g = d.schema.find((x) => x.key === tab) || d.schema[0];
  const val = (f: F) => (f.key in draft ? draft[f.key] : d.values[f.key] ?? f.default ?? (f.type === "bool" ? false : ""));
  const set = (k: string, v: any) => setDraft((x) => ({ ...x, [k]: v }));
  const save = () => run(async () => { const r = await put("/settings", draft); setD({ ...d, values: r.values }); setDraft({}); }, "সেটিংস সংরক্ষণ হয়েছে। সাইটে কয়েক সেকেন্ডে কার্যকর হবে।");
  const test = TESTS[g.key];

  return (
    <>
      <PageHead title="সেটিংস" sub="সব API কি, রং, লোগো, ফিচার ও সংযোগ এখান থেকেই নিয়ন্ত্রণ হয়। গোপন কি এনক্রিপ্ট করে রাখা হয় এবং পুরোটা আর কখনো দেখানো হয় না।">
        {dirty > 0 && <Btn kind="ghost" onClick={() => setDraft({})}>বাতিল</Btn>}
        <Btn onClick={save} disabled={!dirty || busy}>{busy ? "সংরক্ষণ হচ্ছে…" : dirty ? `সংরক্ষণ করুন (${dirty})` : "সংরক্ষণ করুন"}</Btn>
      </PageHead>
      <div className="grid lg:grid-cols-[220px_1fr] gap-4">
        <nav className="card p-2 h-fit flex lg:flex-col gap-1 overflow-x-auto">
          {d.schema.map((x) => (
            <button key={x.key} onClick={() => { setTab(x.key); setTestMsg(null); }} className={`text-left rounded-md px-3 py-2 text-sm font-semibold whitespace-nowrap ${x.key === g.key ? "bg-brand text-white" : "hover:bg-g50"}`}>
              {x.title}{x.fields.some((f) => f.key in draft) && <span className="ml-1.5 text-danger">●</span>}
            </button>
          ))}
        </nav>
        <div className="card p-5">
          <h2 className="font-bold text-lg">{g.title}</h2>
          <p className="text-ink2 text-sm mb-5">{g.description}</p>
          <div className="grid gap-5 md:grid-cols-2">
            {g.fields.map((f) => {
              const v = val(f);
              const wide = ["textarea", "list", "secret"].includes(f.type);
              if (f.type === "bool") return <div key={f.key} className="flex flex-col gap-1 justify-end"><Toggle checked={!!v} onChange={(x) => set(f.key, x)} label={f.label} />{f.help && <span className="text-xs text-ink3">{f.help}</span>}</div>;
              let input: React.ReactNode;
              switch (f.type) {
                case "textarea": input = <textarea className="inp min-h-[90px]" value={v} onChange={(e) => set(f.key, e.target.value)} />; break;
                case "list": input = <textarea className="inp min-h-[130px] font-mono text-[13px]" value={v} onChange={(e) => set(f.key, e.target.value)} />; break;
                case "secret": input = <SecretInput value={v} onChange={(x) => set(f.key, x)} />; break;
                case "number": input = <input className="inp" type="number" step="any" value={v} onChange={(e) => set(f.key, e.target.value === "" ? 0 : Number(e.target.value))} />; break;
                case "select": input = <select className="inp" value={String(v)} onChange={(e) => set(f.key, e.target.value)}>{f.options?.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}</select>; break;
                case "color": input = <div className="flex gap-2"><input type="color" value={v || "#000000"} onChange={(e) => set(f.key, e.target.value)} className="h-[38px] w-12 rounded border border-rule" /><input className="inp font-mono" value={v} onChange={(e) => set(f.key, e.target.value)} /></div>; break;
                case "media": input = <MediaInput value={v ? Number(v) : null} onChange={(id) => set(f.key, id ?? 0)} />; break;
                default: input = <input className="inp" type={f.type === "url" ? "url" : "text"} value={v} onChange={(e) => set(f.key, e.target.value)} />;
              }
              // Keys, ids, addresses and numbers are always typed in Latin, even with Avro on.
              const latin = f.type !== "textarea" && f.type !== "text" || /(_id|_key|_url|_code|_host|_user|_from|_model|_voice|client|price|_lat|_lon|email|phone|subject|adsense|gam_|_txt|robots)/.test(f.key);
              return <div key={f.key} data-latin={latin ? "1" : undefined} className={wide ? "md:col-span-2" : ""}><Field label={f.label} help={f.help}>{input}</Field></div>;
            })}
          </div>
          {g.key === "ai" && <AiUsage />}
          {g.key === "push" && (
            <div className="mt-6 pt-4 border-t border-rule flex flex-wrap items-center gap-3">
              <Btn kind="soft" onClick={async () => {
                if (d.values.vapid_public_key && !confirmAsk("নতুন কী তৈরি করলে আগের সব সাবস্ক্রাইবারকে আবার অনুমতি দিতে হবে। এগোবেন?")) return;
                const r = await run(() => post("/push/keys"), "VAPID কী তৈরি ও সংরক্ষণ হয়েছে");
                if (r) get<{ schema: G[]; values: Record<string, any> }>("/settings").then(setD);
              }}>VAPID কী তৈরি করুন</Btn>
              <span className="text-xs text-ink3">একবার তৈরি করলেই হবে। এরপর “ওয়েব পুশ চালু” করে সংরক্ষণ করুন।</span>
            </div>
          )}
          {test && (
            <div className="mt-6 pt-4 border-t border-rule flex flex-wrap items-center gap-3">
              <Btn kind="soft" onClick={async () => { if (dirty) return toast("err", "আগে সংরক্ষণ করুন, তারপর পরীক্ষা করুন"); setTestMsg(null); const r = await run(() => post(`/settings/test/${test.service}`)); if (r) setTestMsg(r); }}>{test.label}</Btn>
              {testMsg && <span className={`font-semibold text-sm ${testMsg.ok ? "text-accent" : "text-danger"}`}>{testMsg.ok ? "✓ " : "✗ "}{testMsg.message}</span>}
            </div>
          )}
        </div>
      </div>
    </>
  );
}
