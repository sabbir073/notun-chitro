import type { Metadata } from "next";
import "./globals.css";
import { LangGate } from "@/components/Lang";

export const metadata: Metadata = { title: "আজকের আলোকিত সকাল CMS", icons: { icon: "/favicon.png" }, robots: { index: false, follow: false } };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body><LangGate>{children}</LangGate></body>
    </html>
  );
}
