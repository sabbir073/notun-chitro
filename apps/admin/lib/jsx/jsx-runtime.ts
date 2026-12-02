// JSX runtime for the CMS: React's own, plus translation of interface text (see lib/i18n.ts).
import * as R from "react/jsx-runtime";
import { tr } from "./translate";

export const Fragment = R.Fragment;
export const jsx = (type: any, props: any, key?: any) => (R as any).jsx(type, tr(type, props), key);
export const jsxs = (type: any, props: any, key?: any) => (R as any).jsxs(type, tr(type, props), key);
export type { JSX } from "react/jsx-runtime";
