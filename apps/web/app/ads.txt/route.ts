import { site, text } from "@/lib/xml";

export async function GET() {
  const { s } = await site();
  return text(String(s.ads_txt || "") + "\n");
}
