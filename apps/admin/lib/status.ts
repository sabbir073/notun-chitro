// Article workflow states shown across the CMS.
export const STATUS: Record<string, { label: string; tone: "green" | "red" | "amber" | "gray" | "blue" }> = {
  draft: { label: "খসড়া", tone: "gray" }, review: { label: "রিভিউ", tone: "amber" }, scheduled: { label: "নির্ধারিত", tone: "blue" },
  published: { label: "প্রকাশিত", tone: "green" }, unpublished: { label: "অপ্রকাশিত", tone: "red" }, trash: { label: "ট্র্যাশ", tone: "red" },
};
