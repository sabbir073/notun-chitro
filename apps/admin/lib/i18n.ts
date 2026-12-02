import { EN } from "./i18n-en";

/**
 * CMS language. The CMS is written with Bangla text in the code; English is a
 * dictionary from each Bangla string to its English text (lib/i18n-en.ts).
 * English is the default; each person can switch in the header and the choice
 * is remembered in their browser. The public site is always Bangla.
 *
 * Text inside JSX is translated automatically (see lib/jsx/jsx-runtime.ts).
 * Use t() only for text that never passes through JSX, such as confirm().
 */
export type Lang = "en" | "bn";
const BN = /[ঀ-৿]/;
const DIGITS = "০১২৩৪৫৬৭৮৯";
const latin = (s: string) => s.replace(/[০-৯]/g, (d) => String(DIGITS.indexOf(d)));

let lang: Lang = "en";
if (typeof window !== "undefined") {
  try { if (localStorage.getItem("cms-lang") === "bn") lang = "bn"; } catch {}
}
export const getLang = () => lang;
export function setLang(l: Lang) {
  try { localStorage.setItem("cms-lang", l); } catch {}
  location.reload(); // every screen re-renders in the new language
}

/** Strings seen in English mode that have no translation yet (for QA in the browser console: __i18nMissing). */
const missing = new Set<string>();
if (typeof window !== "undefined") (window as any).__i18nMissing = missing;

const PREFIX = ["স্বাগতম,", "ভূমিকা:"];
const SUFFIX = ["এখন খবরটি সম্পাদনা করছেন", "ঠিকানায় পরীক্ষামূলক ইমেইল পাঠানো হয়েছে"];

const NUM = /[0-9০-৯][0-9০-৯,.:%]*/g;
function lookup(core: string): string | undefined {
  const hit = EN[core];
  if (hit !== undefined) return hit;
  // Same sentence with different numbers: "৫ জন" matches the entry "{n} জন".
  const nums: string[] = [];
  const pat = core.replace(NUM, (m) => { nums.push(latin(m)); return "{n}"; });
  if (nums.length) {
    const p = EN[pat];
    if (p !== undefined) { let i = 0; return p.replace(/\{n\}/g, () => nums[i++] ?? ""); }
  }
  return undefined;
}

/** Bangla → the current CMS language. Text without Bangla letters is returned unchanged. */
export function t(s: string): string {
  if (lang === "bn" || !s || !BN.test(s)) return s;
  const lead = s.match(/^\s*/)![0], tail = s.match(/\s*$/)![0];
  const core = s.slice(lead.length, s.length - tail.length);
  const hit = lookup(core);
  if (hit !== undefined) return lead + hit + tail;
  // A name followed or preceded by fixed words: "স্বাগতম, রহিম", "রহিম এখন খবরটি সম্পাদনা করছেন".
  for (const k of PREFIX) if (core.startsWith(k + " ")) return lead + EN[k] + core.slice(k.length) + tail;
  for (const k of SUFFIX) if (core.endsWith(" " + k)) return lead + core.slice(0, -k.length) + EN[k] + tail;
  // Sentence built from pieces around numbers or punctuation: translate it only when every piece is known,
  // so that stories, names and other content typed by editors are never half-translated.
  let all = true;
  const out = core.split(/([0-9০-৯][0-9০-৯,.:%]*|\s*[·|→:()\n]\s*)/).map((part, i) => {
    if (i % 2 || !BN.test(part)) return i % 2 ? latin(part) : part;
    const l = part.match(/^\s*/)![0], r = part.match(/\s*$/)![0];
    const h = lookup(part.slice(l.length, part.length - r.length));
    if (h === undefined) { all = false; return part; }
    return l + h + r;
  }).join("");
  if (!all) { if (missing.size < 2000) missing.add(core); return s; }
  return lead + out + tail;
}
