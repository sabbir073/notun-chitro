export type Img = { id?: number; key: string; w?: number; h?: number; fx?: number; fy?: number; caption?: string; credit?: string; alt?: string };
export type SectionRef = { id: number; slug: string; name: string };
export type Card = {
  id: number; slug: string; type: string; kicker?: string; headline: string; summary?: string; byline?: string;
  section?: SectionRef; image?: Img; video_url?: string; is_breaking?: boolean; is_sponsored?: boolean;
  reading_minutes: number; published_at: string; updated_at: string; event?: { slug: string; name: string }; media_count?: number;
};
export type MenuItem = { id: number; label: string; url: string; icon?: string; highlight?: boolean; new_tab?: boolean; children: MenuItem[] };
export type Ad = { id: number; slot: string; kind: string; media_key?: string; media_w?: number; media_h?: number; target_url: string; html: string; device: string; is_sponsored: boolean };
export type WidgetRow = { label: string; value: string; live?: boolean; key?: string };
export type Widget = { rows?: WidgetRow[]; unit?: string; title?: string; note?: string; city?: string; items?: string[]; edition?: string; updated_at?: string; [k: string]: unknown };
export type Settings = Record<string, any>;
export type Bootstrap = {
  settings: Settings;
  menus: Record<string, MenuItem[]>;
  sections: (SectionRef & { description: string; seo_title: string; seo_desc: string; parent_id: number | null })[];
  breaking: { id: number; text: string; url: string; article_id?: number; show_ticker: boolean; show_banner: boolean }[];
  trending: { id: number; slug: string; name: string }[];
  ads: Record<string, Ad[]>;
  widgets: Record<string, Widget | null>;
};
export type Block = {
  id: number; type: string; title: string; layout: string; config: Record<string, any>;
  articles?: Card[]; latest?: Card[]; popular?: Card[]; shorts?: Card[]; section?: SectionRef;
  columns?: { section: SectionRef | null; layout: string; articles: Card[] }[]; extra?: any;
};
export type Poll = { id: number; question: string; options: { id: number; label: string; votes: number }[]; total: number; is_active: boolean };
