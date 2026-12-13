"use client";

import Link from "next/link";
import { LegalDisclaimer } from "@/components/LegalDisclaimer";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { useAuth } from "@/lib/auth";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";
import { useI18n, type MessageKey } from "@/lib/i18n";

const doKeys: MessageKey[] = [
  "volunteersDoCallback",
  "volunteersDoListen",
  "volunteersDoTranslate",
  "volunteersDoMaterials",
  "volunteersDoAccompany",
  "volunteersDoPoint",
];

const dontKeys: MessageKey[] = [
  "volunteersDontPolice",
  "volunteersDontAdvice",
  "volunteersDontFile",
  "volunteersDontMoney",
  "volunteersDontPromise",
  "volunteersDontOffPlatform",
];

const reqKeys: MessageKey[] = [
  "volunteersReqAge",
  "volunteersReqLang",
  "volunteersReqNy",
  "volunteersReqReliable",
  "volunteersReqConfidential",
];

const processKeys: MessageKey[] = [
  "volunteersProcess1",
  "volunteersProcess2",
  "volunteersProcess3",
  "volunteersProcess4",
];

export default function VolunteersRecruitmentPage() {
  const { user, loading } = useAuth();
  const { t } = useI18n();

  const isVolunteer = Boolean(user?.isVolunteer);
  const ctaHref = isVolunteer
    ? "/volunteer/dashboard"
    : !loading && user
      ? "/volunteer"
      : "/login?next=/volunteer";
  const ctaLabel = isVolunteer ? t("volunteersCtaWorkspace") : t("volunteersApplyCta");

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-8 pb-16 pt-4 sm:space-y-10 sm:py-12">
        <div className="space-y-3">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← {t("back")}
          </Link>
          <h1 className="brand text-3xl sm:text-4xl">{t("volunteersTitle")}</h1>
          <p className="text-base leading-8 text-[var(--muted)] sm:text-[1.05rem]">{t("volunteersLead")}</p>
        </div>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">{t("volunteersDoTitle")}</h2>
          <ul className="list-disc space-y-2 pl-5 leading-8 text-[var(--muted)]">
            {doKeys.map((key) => (
              <li key={key}>{t(key)}</li>
            ))}
          </ul>
        </section>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">{t("volunteersDontTitle")}</h2>
          <ul className="list-disc space-y-2 pl-5 leading-8 text-[var(--muted)]">
            {dontKeys.map((key) => (
              <li key={key}>{t(key)}</li>
            ))}
          </ul>
        </section>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">{t("volunteersReqTitle")}</h2>
          <ul className="list-disc space-y-2 pl-5 leading-8 text-[var(--muted)]">
            {reqKeys.map((key) => (
              <li key={key}>{t(key)}</li>
            ))}
          </ul>
        </section>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">{t("volunteersProcessTitle")}</h2>
          <ol className="list-decimal space-y-3 pl-5 leading-8 text-[var(--muted)]">
            {processKeys.map((key) => (
              <li key={key}>{t(key)}</li>
            ))}
          </ol>
          <p className="leading-8 text-[var(--muted)]">{t("volunteersTimeNote")}</p>
        </section>

        <section className="rounded-xl border border-[rgba(180,35,24,0.25)] bg-[rgba(180,35,24,0.06)] p-4 sm:p-5">
          <h2 className="text-lg font-bold text-[var(--danger)] sm:text-xl">{t("volunteersEmergencyTitle")}</h2>
          <p className="mt-2 leading-8 text-[var(--navy)]">{t("volunteersEmergencyBody")}</p>
        </section>

        <LegalDisclaimer className="rounded-xl border border-[var(--line)] bg-[var(--bg)] px-4 py-3" />

        <section className="space-y-4 rounded-xl border border-[var(--line)] bg-white p-5 sm:p-6">
          <h2 className="text-xl font-bold text-[var(--navy)]">{t("volunteersCtaTitle")}</h2>
          <p className="leading-7 text-[var(--muted)]">{t("volunteersCtaHint")}</p>
          <Link href={ctaHref} className="btn-primary inline-flex w-full justify-center sm:w-auto">
            {ctaLabel} →
          </Link>
          {hasContactEmail ? (
            <p className="text-sm leading-7 text-[var(--muted)]">
              {t("volunteersContact")}{" "}
              <a href={CONTACT_MAILTO} className="font-medium text-[var(--navy)] underline-offset-2 hover:underline">
                {CONTACT_EMAIL}
              </a>
            </p>
          ) : null}
        </section>
      </section>
      <SiteFooter />
    </main>
  );
}
