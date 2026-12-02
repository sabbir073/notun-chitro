"use client";
import { bnInt, get, post, when } from "@/lib/api";
import { Crud } from "@/components/Crud";
import { Badge, Btn, confirmAsk, useAction } from "@/components/ui";

function Reset({ r, reload }: { r: any; reload: () => void }) {
  const { run } = useAction();
  if (!r.totp_enabled) return null;
  return <Btn kind="ghost" small onClick={() => confirmAsk(`${r.name}-এর ২-ধাপ যাচাই রিসেট করবেন?`) && run(() => post(`/users/${r.id}/reset-2fa`), "২-ধাপ যাচাই রিসেট হয়েছে").then(reload)}>2FA রিসেট</Btn>;
}

export default function Users() {
  return (
    <Crud<any>
      title="ব্যবহারকারী" sub="স্টাফ অ্যাকাউন্ট। পাসওয়ার্ড কমপক্ষে ১০ অক্ষর। সম্পাদনার সময় পাসওয়ার্ড খালি রাখলে আগেরটিই থাকবে।"
      path="/users" blank={{ is_active: true, district_id: null }} canDelete={false} addLabel="+ নতুন ব্যবহারকারী"
      ctxLoader={() => Promise.all([get("/lookups"), get("/locations")]).then(([l, loc]) => ({ roles: l.roles, districts: loc.districts }))}
      fields={[
        { key: "name", label: "নাম" },
        { key: "email", label: "ইমেইল" },
        { key: "role_id", label: "ভূমিকা", type: "select", options: (c) => [{ value: 0, label: "বাছুন…" }, ...c.roles.map((r: any) => ({ value: r.id, label: r.name }))] },
        { key: "password", label: "পাসওয়ার্ড", type: "password" },
        { key: "district_id", label: "জেলা (প্রতিনিধির জন্য)", type: "select", nullable: true, options: (c) => c.districts.map((d: any) => ({ value: d.id, label: d.name_bn })) },
        { key: "is_active", label: "সক্রিয়", type: "bool" },
      ]}
      cols={[
        { head: "নাম", cell: (r) => <><b className="block">{r.name}</b><span className="text-xs text-ink3">{r.email}</span></> },
        { head: "ভূমিকা", cell: (r) => r.role_name },
        { head: "২-ধাপ", cell: (r) => (r.totp_enabled ? <Badge tone="green">চালু</Badge> : r.require_2fa ? <Badge tone="amber">সেটআপ বাকি</Badge> : <Badge>নেই</Badge>) },
        { head: "৩০ দিনে প্রকাশ", cell: (r) => bnInt(r.published_30d) },
        { head: "শেষ লগইন", cell: (r) => <span className="text-ink3 whitespace-nowrap">{when(r.last_login_at) || "কখনো না"}</span> },
        { head: "অবস্থা", cell: (r) => (r.is_active ? <Badge tone="green">সক্রিয়</Badge> : <Badge tone="red">নিষ্ক্রিয়</Badge>) },
      ]}
      extra={(r, reload) => <Reset r={r} reload={reload} />}
    />
  );
}
