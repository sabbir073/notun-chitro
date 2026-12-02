// Bijoy (SutonnyMJ family, ANSI) → Unicode Bangla converter.
// Longest match first; then pre-base vowel signs and reph are moved to their Unicode position.
const MAP: [string, string][] = [
  ["Av", "আ"], ["A", "অ"], ["B", "ই"], ["C", "ঈ"], ["D", "উ"], ["E", "ঊ"], ["F", "ঋ"], ["G", "এ"], ["H", "ঐ"], ["I", "ও"], ["J", "ঔ"],
  ["K", "ক"], ["L", "খ"], ["M", "গ"], ["N", "ঘ"], ["O", "ঙ"], ["P", "চ"], ["Q", "ছ"], ["R", "জ"], ["S", "ঝ"], ["T", "ঞ"],
  ["U", "ট"], ["V", "ঠ"], ["W", "ড"], ["X", "ঢ"], ["Y", "ণ"], ["Z", "ত"], ["_", "থ"], ["`", "দ"], ["a", "ধ"], ["b", "ন"],
  ["c", "প"], ["d", "ফ"], ["e", "ব"], ["f", "ভ"], ["g", "ম"], ["h", "য"], ["i", "র"], ["j", "ল"], ["k", "শ"], ["l", "ষ"], ["m", "স"], ["n", "হ"],
  ["o", "ড়"], ["p", "ঢ়"], ["q", "য়"], ["r", "ৎ"], ["s", "ং"], ["t", "ঃ"], ["u", "ঁ"],
  ["0", "০"], ["1", "১"], ["2", "২"], ["3", "৩"], ["4", "৪"], ["5", "৫"], ["6", "৬"], ["7", "৭"], ["8", "৮"], ["9", "৯"],
  ["v", "া"], ["w", "ি"], ["x", "ী"], ["y", "ু"], ["z", "ু"], ["~", "ূ"], ["ƒ", "ূ"], ["‚", "ূ"], ["„", "ৃ"], ["…", "ৃ"],
  ["†", "ে"], ["‡", "ে"], ["ˆ", "ৈ"], ["‰", "ৈ"], ["Š", "ৗ"], ["|", "।"], ["&", "্‌"],
  // phala / joiners
  ["¨", "্য"], ["©", "র্"], ["ª", "্র"], ["«", "্র"], ["Ö", "্র"], ["¡", "্ব"], ["¦", "্ব"], ["^", "্ব"], ["¢", "্ভ"], ["£", "্ভ্র"], ["¤", "ম্"], ["¥", "্ম"], ["§", "্ম"],
  ["¬", "্ল"], ["­", "্ল"], ["®", "ষ্"], ["¯", "স্"], ["è", "্ন"], ["œ", "্ন"], ["š", "ন্"], ["ú", "্প"], ["Œ", "্ক"], ["‹", "্ক"], ["¿", "্ত্র"], ["™", "দ্"], ["˜", "দ্"], ["”", "চ্"], ["›", "্ট"], ["Ÿ", "্ব"],
  // conjuncts
  ["°", "ক্ক"], ["±", "ক্ট"], ["²", "ক্ষ্ণ"], ["³", "ক্ত"], ["´", "ক্ম"], ["µ", "ক্র"], ["¶", "ক্ষ"], ["ÿ", "ক্ষ"], ["·", "ক্স"], ["¸", "গু"], ["¹", "জ্ঞ"], ["º", "গ্দ"], ["»", "গ্ধ"],
  ["¼", "ঙ্ক"], ["½", "ঙ্গ"], ["¾", "জ্জ"], ["À", "জ্ঝ"], ["Á", "জ্ঞ"], ["Â", "ঞ্চ"], ["Ã", "ঞ্ছ"], ["Ä", "ঞ্জ"], ["Å", "ঞ্ঝ"], ["Æ", "ট্ট"], ["Ç", "ড্ড"],
  ["È", "ণ্ট"], ["É", "ণ্ঠ"], ["Ê", "ণ্ড"], ["Ë", "ত্ত"], ["Ì", "ত্থ"], ["Í", "ত্ম"], ["Î", "ত্র"], ["Ï", "দ্দ"], ["×", "দ্ধ"], ["Ø", "দ্ব"], ["Ù", "দ্ম"],
  ["Ú", "ন্ঠ"], ["Û", "ন্ড"], ["Ü", "ন্ধ"], ["Ý", "ন্স"], ["Þ", "প্ট"], ["ß", "প্ত"], ["à", "প্প"], ["á", "প্স"], ["â", "ব্জ"], ["ã", "ব্দ"], ["ä", "ব্ধ"], ["å", "ভ্র"],
  ["æ", "ম্ন"], ["ç", "ম্ফ"], ["é", "ল্ক"], ["ê", "ল্গ"], ["ë", "ল্ট"], ["ì", "ল্ড"], ["í", "ল্প"], ["î", "ল্ফ"], ["ï", "শু"], ["ð", "শ্চ"], ["ñ", "শ্ছ"],
  ["ò", "ষ্ণ"], ["ó", "ষ্ট"], ["ô", "ষ্ঠ"], ["õ", "ষ্ফ"], ["ö", "স্খ"], ["÷", "স্ট"], ["ø", "স্ন"], ["ù", "স্ফ"], ["û", "হু"], ["ü", "হৃ"], ["ý", "হ্ন"], ["þ", "হ্ম"],
  ["iæ", "রু"], ["iƒ", "রূ"], ["i“", "রু"],
  // punctuation
  ["Ò", "“"], ["Ó", "”"], ["Ô", "‘"], ["Õ", "’"], ["Ð", "-"], ["Ñ", "—"], ["\\", "ৎ"],
];
const SORTED = [...MAP].sort((a, b) => b[0].length - a[0].length);
const LOOKUP = new Map(SORTED);
const MAXLEN = SORTED[0][0].length;

const isCons = (c: string) => (c >= "ক" && c <= "হ") || c === "ড়" || c === "ঢ়" || c === "য়" || c === "ৎ";
const PRE = "িেৈ";

export function bijoyToUnicode(src: string): string {
  // 1. character mapping
  let out = "";
  for (let i = 0; i < src.length; ) {
    let hit = false;
    for (let n = Math.min(MAXLEN, src.length - i); n > 0; n--) {
      const u = LOOKUP.get(src.substr(i, n));
      if (u !== undefined) { out += u; i += n; hit = true; break; }
    }
    if (!hit) out += src[i++];
  }
  out = out.normalize("NFC").replace(/ড়/g, "ড়").replace(/ঢ়/g, "ঢ়").replace(/য়/g, "য়");
  // 2. reorder: in Bijoy ি ে ৈ are typed before the consonant cluster, reph after it
  const ch = Array.from(out);
  const res: string[] = [];
  for (let i = 0; i < ch.length; i++) {
    const c = ch[i];
    if (PRE.includes(c) && i + 1 < ch.length && isCons(ch[i + 1])) {
      // take the whole cluster: C (্ C)*
      let j = i + 1;
      const cluster = [ch[j]];
      while (j + 2 < ch.length && ch[j + 1] === "্" && isCons(ch[j + 2])) { cluster.push("্", ch[j + 2]); j += 2; }
      // trailing reph belongs in front of the cluster
      if (ch[j + 1] === "র" && ch[j + 2] === "্" && !isCons(ch[j + 3] ?? "")) { cluster.unshift("র", "্"); j += 2; }
      res.push(...cluster, c);
      i = j;
      continue;
    }
    res.push(c);
  }
  let s = res.join("");
  // reph typed after a cluster (optionally followed by vowel sign): move before it
  s = s.replace(/((?:[ক-হড়ঢ়য়]্)*[ক-হড়ঢ়য়])([ািীুূৃেৈোৌ]?)র্(?![ক-হড়ঢ়য়])/g, "র্$1$2");
  // 3. compose split vowels and tidy
  return s.replace(/ো/g, "ো").replace(/ৌ/g, "ৌ").replace(/অা/g, "আ").replace(/্‌(?=[ক-হ])/g, "্").replace(/্্/g, "্").replace(/([ািীুূৃেৈোৌ])ঁ/g, "$1ঁ");
}

/** Heuristic: text looks like Bijoy if it is mostly ASCII letters with typical Bijoy marks and no Bangla code points. */
export function looksLikeBijoy(s: string) {
  if (/[ঀ-৿]/.test(s) || s.length < 4) return false;
  return /[†‡ˆ‰¨©ª«]|[A-Za-z]v[ ,|]|\w\|/.test(s);
}
