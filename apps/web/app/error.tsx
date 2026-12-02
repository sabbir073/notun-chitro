"use client";

export default function Error({ reset }: { error: Error; reset: () => void }) {
  return (
    <div className="wrap py-20 text-center">
      <h1 className="h-serif font-bold text-[26px]">সাময়িক সমস্যা হয়েছে</h1>
      <p className="text-ink2 mt-2">কিছুক্ষণ পর আবার চেষ্টা করুন।</p>
      <button onClick={reset} className="mt-6 bg-brand text-white rounded px-6 py-2.5 font-semibold">আবার চেষ্টা করুন</button>
    </div>
  );
}
