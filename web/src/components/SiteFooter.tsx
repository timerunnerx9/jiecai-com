"use client";

import Link from "next/link";
import { CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";
import { useI18n } from "@/lib/i18n";

export function SiteFooter() {
  const { t } = useI18n();

  return (
    <footer className="site-footer">
      <div className="shell space-y-3 py-5 text-sm text-[var(--muted)]">
        <p className="max-w-4xl leading-6">{t("disclaimer")}</p>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p>{t("footerCopy")}</p>
          <div className="flex flex-wrap items-center gap-4">
            {hasContactEmail ? <a href={CONTACT_MAILTO}>{t("contact")}</a> : null}
            <Link href="/privacy">{t("privacy")}</Link>
            <Link href="/terms">{t("terms")}</Link>
            <Link href="/privacy" className="inline-flex items-center gap-1">
              <svg viewBox="0 0 20 20" className="h-4 w-4" fill="currentColor" aria-hidden>
                <path d="M10 2 3 5v5c0 4.2 2.9 8.1 7 9 4.1-.9 7-4.8 7-9V5l-7-3Zm0 2.2 5 2.1v3.7c0 3.2-2.1 6.1-5 6.9-2.9-.8-5-3.7-5-6.9V6.3l5-2.1Z" />
              </svg>
              {t("safety")}
            </Link>
          </div>
        </div>
      </div>
    </footer>
  );
}
