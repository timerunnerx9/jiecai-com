"use client";

import { useI18n } from "@/lib/i18n";

/** Fixed site-wide notice: always visible, not dismissible. */
export function TestModeBanner() {
  const { t } = useI18n();

  return (
    <div
      role="status"
      aria-live="polite"
      className="sticky top-0 z-[60] border-b-2 border-[#7f1d1d] bg-[#fbbf24] text-[#7f1d1d]"
      style={{ minHeight: "var(--test-mode-banner-height)" }}
    >
      <p className="flex min-h-[var(--test-mode-banner-height)] items-center justify-center px-3 py-1.5 text-center text-xs font-bold leading-snug tracking-wide sm:text-sm">
        {t("testModeBanner")}
      </p>
    </div>
  );
}
