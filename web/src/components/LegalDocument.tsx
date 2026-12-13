"use client";

import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";
import { useI18n } from "@/lib/i18n";
import { legalSections } from "@/lib/legal-copy";

export function LegalDocument({ kind }: { kind: "privacy" | "terms" }) {
  const { t, locale } = useI18n();
  const title = kind === "privacy" ? t("privacy") : t("terms");
  const sections = legalSections(kind, locale);

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-5 py-12">
        <Link href="/" className="text-sm text-[var(--muted)]">
          ← {t("back")}
        </Link>
        <h1 className="brand text-4xl">{title}</h1>
        <p className="rounded-xl border border-[rgba(180,35,24,0.25)] bg-[rgba(180,35,24,0.06)] px-4 py-3 text-sm leading-6 text-[var(--navy)]">
          {t("legalBetaBanner")}
        </p>
        <p className="leading-8 text-[var(--muted)]">{t("legalDisclaimerShort")}</p>
        {sections.map((section) => (
          <div key={section.heading} className="space-y-2">
            <h2 className="text-xl font-bold text-[var(--navy)]">{section.heading}</h2>
            {section.body.map((para) => (
              <p key={para.slice(0, 24)} className="leading-8 text-[var(--muted)]">
                {para}
              </p>
            ))}
          </div>
        ))}
        {hasContactEmail ? (
          <p className="leading-8 text-[var(--muted)]">
            {t("contact")}：{" "}
            <a href={CONTACT_MAILTO} className="font-medium text-[var(--navy)] underline-offset-2 hover:underline">
              {CONTACT_EMAIL}
            </a>
          </p>
        ) : null}
      </section>
      <SiteFooter />
    </main>
  );
}
