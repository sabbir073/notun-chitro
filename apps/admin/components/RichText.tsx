"use client";
import { useEffect, useState } from "react";
import { EditorContent, useEditor, type Editor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import Link from "@tiptap/extension-link";
import Image from "@tiptap/extension-image";
import Youtube from "@tiptap/extension-youtube";
import Placeholder from "@tiptap/extension-placeholder";
import { bijoyToUnicode, looksLikeBijoy } from "@/lib/bijoy";
import { MediaPicker } from "@/components/Media";
import { srcPart } from "@/lib/api";
import { avroOn, feed, type Word } from "@/lib/avro";
import { t } from "@/lib/i18n";
import { parseAvro } from "@/lib/avro-lib";
import { useRef } from "react";

function Tool({ on, active, title, children }: { on: () => void; active?: boolean; title: string; children: React.ReactNode }) {
  return <button type="button" title={title} aria-label={title} onMouseDown={(e) => e.preventDefault()} onClick={on} className={`min-w-8 h-8 px-2 rounded text-sm font-bold ${active ? "bg-brand text-white" : "hover:bg-g50"}`}>{children}</button>;
}

/** Block editor for article body. Emits Tiptap JSON and HTML (the API sanitises the HTML again). */
export function RichText({ html, onChange, readOnly }: { html: string; onChange: (html: string, json: any, words: number) => void; readOnly?: boolean }) {
  const [pick, setPick] = useState(false);
  // Avro phonetic: the word being typed in the editor (see lib/avro.ts for plain fields).
  const word = useRef<Word>({ latin: "", start: -1, len: 0 });
  const editor = useEditor({
    immediatelyRender: false,
    editable: !readOnly,
    extensions: [
      StarterKit.configure({ heading: { levels: [2, 3] } }),
      Link.configure({ openOnClick: false, HTMLAttributes: { rel: "noopener" } }),
      Image,
      Youtube.configure({ nocookie: true, width: 640, height: 360 }),
      Placeholder.configure({ placeholder: t("এখানে খবর লিখুন… বিজয় ফন্টের লেখা পেস্ট করলে নিজে থেকে ইউনিকোড হয়ে যাবে।") }),
    ],
    content: html || "",
    editorProps: {
      attributes: { "aria-label": t("খবরের মূল লেখা") },
      // Reporters often paste Bijoy (SutonnyMJ) text from Word; convert it on the way in.
      transformPastedText: (t) => (looksLikeBijoy(t) ? bijoyToUnicode(t) : t),
      handleTextInput: (view, from, to, text) => {
        const w = word.current;
        if (!avroOn() || text.length !== 1 || /\s/.test(text)) { w.start = -1; return false; }
        const same = w.start >= 0 && from === to && w.start + w.len === from;
        if (!same) { w.latin = ""; w.start = from; w.len = 0; }
        const out = feed(w, text);
        view.dispatch(view.state.tr.insertText(out, w.start, same ? from : to));
        w.len = out.length;
        return true;
      },
      handleKeyDown: (view, ev) => {
        const w = word.current;
        if (ev.key === "Backspace" && avroOn() && w.start >= 0 && w.latin.length > 1 && view.state.selection.empty && view.state.selection.from === w.start + w.len) {
          w.latin = w.latin.slice(0, -1);
          const out = parseAvro(w.latin);
          view.dispatch(view.state.tr.insertText(out, w.start, w.start + w.len));
          w.len = out.length;
          return true;
        }
        if (ev.key.length > 1 && ev.key !== "Shift") w.start = -1;
        return false;
      },
      handleClick: () => { word.current.start = -1; return false; },
    },
    onUpdate: ({ editor }) => {
      const text = editor.getText();
      onChange(editor.getHTML(), editor.getJSON(), text.trim() ? text.trim().split(/\s+/).length : 0);
    },
  });
  useEffect(() => { editor?.setEditable(!readOnly); }, [editor, readOnly]);
  if (!editor) return <div className="card min-h-[480px]" />;
  const e: Editor = editor;
  const c = () => e.chain().focus();
  const link = () => { const prev = e.getAttributes("link").href || ""; const url = window.prompt(t("লিংক (খালি রাখলে লিংক সরবে)"), prev); if (url === null) return; url ? c().extendMarkRange("link").setLink({ href: url }).run() : c().unsetLink().run(); };
  const bijoy = () => {
    const { from, to, empty } = e.state.selection;
    if (empty) return window.alert(t("আগে বিজয় লেখাটুকু সিলেক্ট করুন।"));
    c().insertContentAt({ from, to }, bijoyToUnicode(e.state.doc.textBetween(from, to, "\n"))).run();
  };
  return (
    <div className="card editor">
      <div className="flex flex-wrap items-center gap-0.5 border-b border-rule px-2 py-1.5 sticky top-14 bg-white z-10 rounded-t-[10px]">
        <Tool title="মোটা" on={() => c().toggleBold().run()} active={e.isActive("bold")}>B</Tool>
        <Tool title="বাঁকা" on={() => c().toggleItalic().run()} active={e.isActive("italic")}><i>I</i></Tool>
        <Tool title="উপশিরোনাম" on={() => c().toggleHeading({ level: 2 }).run()} active={e.isActive("heading", { level: 2 })}>H2</Tool>
        <Tool title="ছোট উপশিরোনাম" on={() => c().toggleHeading({ level: 3 }).run()} active={e.isActive("heading", { level: 3 })}>H3</Tool>
        <Tool title="উদ্ধৃতি" on={() => c().toggleBlockquote().run()} active={e.isActive("blockquote")}>❝</Tool>
        <Tool title="বুলেট তালিকা" on={() => c().toggleBulletList().run()} active={e.isActive("bulletList")}>•≡</Tool>
        <Tool title="সংখ্যা তালিকা" on={() => c().toggleOrderedList().run()} active={e.isActive("orderedList")}>1.</Tool>
        <Tool title="লিংক" on={link} active={e.isActive("link")}>🔗</Tool>
        <Tool title="ছবি বসান" on={() => setPick(true)}>🖼 ছবি</Tool>
        <Tool title="ইউটিউব ভিডিও" on={() => { const u = window.prompt(t("ইউটিউব লিংক")); if (u) c().setYoutubeVideo({ src: u }).run(); }}>▶ ভিডিও</Tool>
        <Tool title="বিভাজক রেখা" on={() => c().setHorizontalRule().run()}>―</Tool>
        <span className="w-px h-5 bg-rule mx-1" />
        <Tool title="সিলেক্ট করা বিজয় লেখা ইউনিকোড করুন" on={bijoy}>বিজয়→ইউনিকোড</Tool>
        <span className="flex-1" />
        <Tool title="আগের অবস্থা" on={() => c().undo().run()}>↶</Tool>
        <Tool title="পরের অবস্থা" on={() => c().redo().run()}>↷</Tool>
      </div>
      <EditorContent editor={e} />
      {pick && <MediaPicker onClose={() => setPick(false)} onPick={(m) => { c().setImage({ src: `/img/insecure/rs:fit:1200:0/${srcPart(m.key)}`, alt: m.alt || m.caption, title: [m.caption, m.credit].filter(Boolean).join(" · ") }).run(); setPick(false); }} />}
    </div>
  );
}
