import type { Img } from "./types";

/** Builds an imgproxy URL (served through /img on the same domain). */
export function imgUrl(img: Img | null | undefined, w: number, h: number) {
  if (!img?.key) return "";
  const fx = (img.fx ?? 0.5).toFixed(2), fy = (img.fy ?? 0.5).toFixed(2);
  return `/img/insecure/rs:fill:${w}:${h}:1/g:fp:${fx}:${fy}/plain/s3://media/${img.key}`;
}

export function mediaUrl(key: string | undefined) {
  return key ? `/media/${key}` : "";
}
