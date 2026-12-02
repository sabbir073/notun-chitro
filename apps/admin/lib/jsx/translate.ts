import { getLang, t } from "../i18n";

// Props that hold data, addresses or code, never interface text.
const SKIP = new Set(["value", "defaultValue", "html", "href", "src", "id", "name", "className", "type", "kind", "path", "style", "dangerouslySetInnerHTML", "data", "rows", "row", "item", "items"]);
// On plain HTML tags only these can carry interface text.
const HOST = new Set(["children", "placeholder", "title", "aria-label", "alt", "label"]);
const BN = /[ঀ-৿]/;

const one = (v: unknown) => (typeof v === "string" && BN.test(v) ? t(v) : v);

/** Returns props with interface text translated (a copy only when something changed). */
export function tr(type: unknown, props: any) {
  if (getLang() === "bn" || !props) return props;
  // Text typed by the editor stays as typed.
  if (type === "textarea" || type === "input") return swap(props, ["placeholder", "title", "aria-label"]);
  const keys = typeof type === "string" ? Object.keys(props).filter((k) => HOST.has(k)) : Object.keys(props).filter((k) => !SKIP.has(k));
  return swap(props, keys);
}

function swap(props: any, keys: string[]) {
  let out = props;
  for (const k of keys) {
    const v = props[k];
    let n: unknown = v;
    if (typeof v === "string") n = one(v);
    else if (k === "children" && Array.isArray(v) && v.some((c) => typeof c === "string" && BN.test(c))) n = v.map(one);
    if (n !== v) { if (out === props) out = { ...props }; out[k] = n; }
  }
  return out;
}
