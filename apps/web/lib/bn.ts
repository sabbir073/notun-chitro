// Bangla number, date and calendar helpers (pure, usable on server and client).
const DIGITS = "০১২৩৪৫৬৭৮৯";
export const bnNum = (v: string | number | null | undefined) =>
  String(v ?? "").replace(/[0-9]/g, (d) => DIGITS[+d]);

const MONTHS = ["জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর"];
const DAYS = ["রবিবার", "সোমবার", "মঙ্গলবার", "বুধবার", "বৃহস্পতিবার", "শুক্রবার", "শনিবার"];
const BN_MONTHS = ["বৈশাখ", "জ্যৈষ্ঠ", "আষাঢ়", "শ্রাবণ", "ভাদ্র", "আশ্বিন", "কার্তিক", "অগ্রহায়ণ", "পৌষ", "মাঘ", "ফাল্গুন", "চৈত্র"];
const HIJRI_MONTHS = ["মহররম", "সফর", "রবিউল আউয়াল", "রবিউস সানি", "জমাদিউল আউয়াল", "জমাদিউস সানি", "রজব", "শাবান", "রমজান", "শাওয়াল", "জিলকদ", "জিলহজ"];

/** Returns y/m/d/weekday in Asia/Dhaka for a Date. */
export function dhakaParts(d: Date) {
  const p = new Intl.DateTimeFormat("en-GB", { timeZone: "Asia/Dhaka", year: "numeric", month: "numeric", day: "numeric", weekday: "short", hour: "numeric", minute: "numeric", hour12: false }).formatToParts(d);
  const get = (t: string) => p.find((x) => x.type === t)?.value || "";
  const wd = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"].indexOf(get("weekday"));
  return { y: +get("year"), m: +get("month"), d: +get("day"), wd, h: +get("hour") % 24, min: +get("minute") };
}

export function bnDate(iso: string | Date | null | undefined, withTime = false) {
  if (!iso) return "";
  const d = typeof iso === "string" ? new Date(iso) : iso;
  const p = dhakaParts(d);
  let s = `${bnNum(p.d)} ${MONTHS[p.m - 1]} ${bnNum(p.y)}`;
  if (withTime) s += `, ${bnTime(d)}`;
  return s;
}

export function bnTime(d: Date) {
  const p = dhakaParts(d);
  const h12 = p.h % 12 || 12;
  return `${bnNum(h12)}:${bnNum(String(p.min).padStart(2, "0"))}`;
}

/** Revised Bangladesh calendar (Bangla Academy, 2019): Boishakh starts 14 April. */
export function bangabda(d: Date) {
  const p = dhakaParts(d);
  const utc = Date.UTC(p.y, p.m - 1, p.d);
  const yearStart = (y: number) => Date.UTC(y, 3, 14);
  let gy = p.y;
  if (utc < yearStart(gy)) gy -= 1;
  const by = gy - 593;
  let days = Math.round((utc - yearStart(gy)) / 86400000);
  const leap = ((gy + 1) % 4 === 0 && (gy + 1) % 100 !== 0) || (gy + 1) % 400 === 0; // Falgun gets 30 days in leap years
  const lens = [31, 31, 31, 31, 31, 31, 30, 30, 30, 30, leap ? 30 : 29, 30];
  let m = 0;
  while (m < 11 && days >= lens[m]) { days -= lens[m]; m++; }
  return `${bnNum(days + 1)} ${BN_MONTHS[m]} ${bnNum(by)}`;
}

export function hijri(d: Date, adjustDays = 0) {
  const shifted = new Date(d.getTime() + adjustDays * 86400000);
  try {
    const p = new Intl.DateTimeFormat("en-u-ca-islamic-umalqura", { timeZone: "Asia/Dhaka", day: "numeric", month: "numeric", year: "numeric" }).formatToParts(shifted);
    const g = (t: string) => p.find((x) => x.type === t)?.value || "";
    return `${bnNum(g("day"))} ${HIJRI_MONTHS[+g("month") - 1]} ${bnNum(g("year").replace(/\D/g, ""))}`;
  } catch {
    return "";
  }
}

export function dateLine(d: Date, opts: { bangla?: boolean; hijri?: boolean; hijriAdjust?: number }) {
  const p = dhakaParts(d);
  const parts = [`${DAYS[p.wd]}, ${bnNum(p.d)} ${MONTHS[p.m - 1]} ${bnNum(p.y)}`];
  if (opts.bangla !== false) parts.push(bangabda(d));
  if (opts.hijri !== false) {
    const h = hijri(d, opts.hijriAdjust || 0);
    if (h) parts.push(h);
  }
  return parts.join(" · ");
}

/** Relative time under 24 hours, absolute date after that. */
export function relTime(iso: string | null | undefined, now = Date.now()) {
  if (!iso) return "";
  const t = new Date(iso).getTime();
  const diff = Math.max(0, Math.floor((now - t) / 1000));
  if (diff < 60) return "এইমাত্র";
  if (diff < 3600) return `${bnNum(Math.floor(diff / 60))} মিনিট আগে`;
  if (diff < 86400) return `${bnNum(Math.floor(diff / 3600))} ঘণ্টা আগে`;
  return bnDate(iso);
}
