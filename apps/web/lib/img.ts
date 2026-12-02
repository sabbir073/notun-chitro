import type { Img } from "./types";

/** imgproxy source, base64url-encoded so the URL has no "//" for proxies to rewrite. */
export const srcPart = (key: string) => btoa(`s3://media/${key}`).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");

/** Builds an imgproxy URL (served through /img on the same domain). */
export function imgUrl(img: Img | null | undefined, w: number, h: number) {
  if (!img?.key) return "";
  const fx = (img.fx ?? 0.5).toFixed(2), fy = (img.fy ?? 0.5).toFixed(2);
  return `/img/insecure/rs:fill:${w}:${h}:1/g:fp:${fx}:${fy}/${srcPart(img.key)}`;
}

export function mediaUrl(key: string | undefined) {
  return key ? `/media/${key}` : "";
}
