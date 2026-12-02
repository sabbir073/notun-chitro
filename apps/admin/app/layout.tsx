import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = { title: "নতুন চিত্র CMS", robots: { index: false, follow: false } };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="bn">
      <body>{children}</body>
    </html>
  );
}
