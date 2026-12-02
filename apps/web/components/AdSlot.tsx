import type { Ad } from "@/lib/types";
import { mediaUrl } from "@/lib/img";

const SIZES: Record<string, [number, number]> = {
  header_leaderboard: [970, 90], home_leaderboard: [970, 90], home_between: [970, 250], section_top: [970, 90],
  sidebar_top: [300, 250], sidebar_sticky: [300, 600], article_inline_1: [728, 90], article_inline_2: [728, 90], mobile_sticky: [320, 50],
};

function One({ ad, w, h, label, className }: { ad: Ad; w: number; h: number; label: string; className: string }) {
  return (
    <aside className={`mx-auto w-full lowdata-hide ${className}`} style={ad.kind === "image" ? { maxWidth: w, aspectRatio: `${w}/${h}` } : { maxWidth: w, minHeight: h }} aria-label={label}>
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

/**
 * Renders the highest-priority ad for a slot, honouring its device target
 * (a "desktop only" ad never shows on phones and the other way round).
 * Space is reserved so the page never jumps. With hideEmpty the slot takes
 * no room until an ad is booked for it.
 */
export function AdSlot({ slot, ads, enabled, label = "বিজ্ঞাপন", className = "", hideEmpty = false }: { slot: string; ads: Record<string, Ad[]>; enabled: boolean; label?: string; className?: string; hideEmpty?: boolean }) {
  if (!enabled) return null;
  const [w, h] = SIZES[slot] || [300, 250];
  const list = ads[slot] || [];
  const desktop = list.find((a) => a.device !== "mobile");
  const mobile = list.find((a) => a.device !== "desktop");
  if (!desktop && !mobile) {
    if (hideEmpty) return null;
    return (
      <div className={`mx-auto w-full flex items-center justify-center border border-dashed border-rule bg-paper text-ink3 text-[13px] lowdata-hide ${className}`} style={{ maxWidth: w, aspectRatio: `${w}/${h}` }} aria-hidden>
        {label} · {w}×{h}
      </div>
    );
  }
  if (desktop && mobile && desktop.id === mobile.id) return <One ad={desktop} w={w} h={h} label={label} className={className} />;
  return (
    <>
      {desktop && <One ad={desktop} w={w} h={h} label={label} className={`hidden md:block ${className}`} />}
      {mobile && <One ad={mobile} w={w} h={h} label={label} className={`md:hidden ${className}`} />}
    </>
  );
}
