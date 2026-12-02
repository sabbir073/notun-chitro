"use client";
import { useSyncExternalStore } from "react";
import { parseAvro } from "./avro-lib";

/**
 * Avro phonetic typing for the whole CMS. When on, Latin keystrokes in text
 * fields and in the article editor become Bangla as the reporter types
 * ("ami" → "আমি"). Toggle with the header button or Ctrl+M (Avro's own shortcut).
 */
let on = false;
const subs = new Set<() => void>();
export const avroOn = () => on;
export function setAvro(v: boolean) {
  on = v;
  try { localStorage.setItem("avro", v ? "1" : "0"); } catch {}
  subs.forEach((f) => f());
}
export const useAvro = () => useSyncExternalStore((f) => { subs.add(f); return () => { subs.delete(f); }; }, () => on, () => false);

/** A word being typed: its Latin keys so far and how many characters of Bangla they produced. */
export type Word = { latin: string; start: number; len: number };
/** Adds one key to the word and returns the Bangla to show in place of the previous output. */
export function feed(w: Word, ch: string) { w.latin += ch; const out = parseAvro(w.latin); return out; }

type Field = HTMLInputElement | HTMLTextAreaElement;
const state: { el: Field | null; w: Word } = { el: null, w: { latin: "", start: 0, len: 0 } };
const reset = () => { state.el = null; state.w = { latin: "", start: 0, len: 0 }; };

function eligible(t: EventTarget | null): t is Field {
  if (!(t instanceof HTMLTextAreaElement || t instanceof HTMLInputElement) || t.readOnly) return false;
  // Addresses, codes and keys stay in Latin: mark the field or a parent with data-latin.
  if (t.closest("[data-latin]") || t.classList.contains("font-mono") || ["numeric", "decimal", "url", "email", "tel"].includes(t.inputMode)) return false;
  return t instanceof HTMLTextAreaElement || t.type === "text" || t.type === "search";
}

function write(el: Field, from: number, to: number, text: string) {
  const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
  const next = el.value.slice(0, from) + text + el.value.slice(to);
  Object.getOwnPropertyDescriptor(proto, "value")!.set!.call(el, next); // lets React see the change
  const pos = from + text.length;
  el.setSelectionRange(pos, pos);
  el.dispatchEvent(new Event("input", { bubbles: true }));
}

let installed = false;
/** Installs the document-level listeners once (called from the CMS shell). */
export function installAvro() {
  if (installed || typeof document === "undefined") return;
  installed = true;
  try { on = localStorage.getItem("avro") === "1"; } catch {}
  subs.forEach((f) => f());
  document.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "m") { e.preventDefault(); setAvro(!on); reset(); }
  });
  document.addEventListener("beforeinput", (ev) => {
    const e = ev as InputEvent;
    if (!on || e.isComposing || !eligible(e.target)) return;
    const el = e.target;
    const caret = el.selectionStart ?? 0, end = el.selectionEnd ?? caret;
    const same = state.el === el && caret === end && state.w.start + state.w.len === caret;
    if (e.inputType === "insertText" && e.data && e.data.length === 1 && !/\s/.test(e.data)) {
      if (!same) { state.el = el; state.w = { latin: "", start: caret, len: 0 }; }
      const out = feed(state.w, e.data);
      e.preventDefault();
      write(el, state.w.start, same ? caret : end, out);
      state.w.len = out.length;
    } else if (e.inputType === "deleteContentBackward" && same && state.w.latin.length > 1) {
      state.w.latin = state.w.latin.slice(0, -1);
      const out = parseAvro(state.w.latin);
      e.preventDefault();
      write(el, state.w.start, caret, out);
      state.w.len = out.length;
    } else reset();
  }, true);
  document.addEventListener("mousedown", reset, true);
  document.addEventListener("focusout", reset, true);
}
