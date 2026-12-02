import type { Metadata } from "next";
import "./globals.css";
import { LangGate } from "@/components/Lang";

export const metadata: Metadata = { title: "নতুন চিত্র CMS", robots: { index: false, follow: false } };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body><LangGate>{children}</LangGate></body>
    </html>
  );
}
