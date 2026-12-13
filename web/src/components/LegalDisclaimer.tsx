"use client";

import { useI18n } from "@/lib/i18n";

export function LegalDisclaimer({ className = "" }: { className?: string }) {
  const { t } = useI18n();
  return (
    <p className={`text-sm leading-6 text-[var(--muted)] ${className}`.trim()}>
      {t("legalDisclaimerShort")}
    </p>
  );
}
