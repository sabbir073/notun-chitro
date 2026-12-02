import * as R from "react/jsx-dev-runtime";
import { tr } from "./translate";

export const Fragment = R.Fragment;
export const jsxDEV = (type: any, props: any, key: any, isStatic: any, source: any, self: any) => (R as any).jsxDEV(type, tr(type, props), key, isStatic, source, self);
export type { JSX } from "react/jsx-dev-runtime";
