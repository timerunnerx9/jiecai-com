"use client";

import Link from "next/link";
import { HelpIcon, VolunteerIcon } from "@/components/RoleIcons";
import { LegalDisclaimer } from "@/components/LegalDisclaimer";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { useI18n } from "@/lib/i18n";

export default function LandingPage() {
  const { t } = useI18n();

  const volunteerHref = "/volunteers";
  const helpHref = "/help";

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />

      <section className="shell flex flex-1 flex-col justify-center gap-8 py-10 sm:gap-10 sm:py-14">
        <div className="rise mx-auto max-w-3xl text-center">
          <h1 className="brand text-[2rem] leading-tight sm:text-5xl md:text-[3.25rem]">
            {t("headline")}
          </h1>
          <div className="mx-auto my-4 h-px w-20 bg-[var(--line)] sm:my-5 sm:w-24" />
          <p className="mx-auto max-w-2xl text-sm leading-7 text-[var(--muted)] sm:text-base sm:leading-8">
            {t("subhead")}
          </p>
        </div>

        <div className="mx-auto grid w-full max-w-4xl gap-4 sm:gap-6 md:grid-cols-2">
          <div className="role-card rise rise-delay">
            <VolunteerIcon />
            <div>
              <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">{t("volunteer")}</h2>
              <p className="mt-2 text-sm text-[var(--muted)] sm:text-base">{t("volunteerHint")}</p>
            </div>
            <Link href={volunteerHref} className="btn-primary w-full sm:w-auto sm:self-start">
              {t("volunteerCta")} →
            </Link>
          </div>

          <div className="role-card rise rise-delay-2">
            <HelpIcon />
            <div>
              <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">{t("needHelp")}</h2>
              <p className="mt-2 text-sm text-[var(--muted)] sm:text-base">{t("needHelpHint")}</p>
            </div>
            <div className="flex flex-col gap-2 sm:self-start">
              <Link href={helpHref} className="btn-primary w-full sm:w-auto">
                {t("needHelpCta")} →
              </Link>
              <p className="text-center text-xs leading-5 text-[var(--muted)] sm:text-left sm:text-sm">
                {t("emergencyNote")}
              </p>
            </div>
          </div>
        </div>

        <LegalDisclaimer className="mx-auto max-w-2xl text-center" />
      </section>

      <SiteFooter />
    </main>
  );
}
