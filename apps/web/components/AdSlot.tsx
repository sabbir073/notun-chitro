import type { Ad } from "@/lib/types";
import { mediaUrl } from "@/lib/img";

const SIZES: Record<string, [number, number]> = {
  header_leaderboard: [970, 90], home_leaderboard: [970, 90], home_between: [970, 250], section_top: [970, 90],
  sidebar_top: [300, 250], sidebar_sticky: [300, 600], article_inline_1: [728, 90], article_inline_2: [728, 90], mobile_sticky: [320, 50],
};

/** Renders the highest-priority ad for a slot. Space is reserved so the page never jumps. */
export function AdSlot({ slot, ads, enabled, label = "বিজ্ঞাপন", className = "" }: { slot: string; ads: Record<string, Ad[]>; enabled: boolean; label?: string; className?: string }) {
  if (!enabled) return null;
  const [w, h] = SIZES[slot] || [300, 250];
  const ad = (ads[slot] || [])[0];
  const box = { maxWidth: w, aspectRatio: `${w}/${h}` } as const;
  if (!ad) {
    return (
      <div className={`mx-auto w-full flex items-center justify-center border border-dashed border-rule bg-paper text-ink3 text-[13px] lowdata-hide ${className}`} style={box} aria-hidden>
        {label} · {w}×{h}
      </div>
    );
  }
  return (
    <aside className={`mx-auto w-full lowdata-hide ${className}`} style={ad.kind === "image" ? box : { maxWidth: w, minHeight: h }} aria-label={label}>
      {ad.is_sponsored && <div className="text-[11px] text-ink3 text-right">{label}</div>}
      {ad.kind === "image" && ad.media_key ? (
        <a href={`/api/v1/public/ads/${ad.id}/click`} target="_blank" rel="sponsored noopener">
          <img src={mediaUrl(ad.media_key)} width={ad.media_w || w} height={ad.media_h || h} alt={label} loading="lazy" className="w-full h-full object-contain" />
        </a>
      ) : (
        <div dangerouslySetInnerHTML={{ __html: ad.html }} />
      )}
    </aside>
  );
}
