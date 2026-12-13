"use client";

import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";
import { useI18n } from "@/lib/i18n";

const extra = {
  zh: [
    { q: "求助需要注册吗？", a: "不需要。留下电话并说明情况即可。" },
    { q: "志愿者会做什么？", a: "回电核实细节，协助准备材料、翻译并陪你完成报警。报案由你本人提交或签字。" },
    { q: "这是官方报警系统吗？", a: "不是。我们协助你对接正规报警流程，不替代警方。" },
    { q: "一定能成功立案吗？", a: "不能保证。本平台由志愿者提供援助，但不保证一定能成功立案或获得警方受理。" },
  ],
  en: [
    { q: "Do I need an account to request help?", a: "No. Leave a phone number and describe what happened." },
    {
      q: "What do volunteers do?",
      a: "They call back to confirm details, help prepare materials, translate, and accompany you. You submit or sign the report yourself.",
    },
    { q: "Is this an official police reporting system?", a: "No. We help you connect to official reporting. We do not replace the police." },
    {
      q: "Will a case definitely be filed?",
      a: "No. Volunteers assist, but we cannot guarantee police will file or accept a report.",
    },
  ],
};

export default function FaqPage() {
  const { t, locale } = useI18n();
  const items = [
    ...extra[locale],
    { q: t("faqFileForMeQ"), a: t("faqFileForMeA") },
  ];

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-6 py-12">
        <Link href="/" className="text-sm text-[var(--muted)]">
          ← {t("back")}
        </Link>
        <h1 className="brand text-4xl">{t("navFaq")}</h1>
        <div className="panel space-y-4 p-6 leading-7">
          {items.map((item) => (
            <div key={item.q}>
              <p className="font-semibold">{item.q}</p>
              <p className="text-[var(--muted)]">{item.a}</p>
            </div>
          ))}
          {hasContactEmail ? (
            <div>
              <p className="font-semibold">{t("contact")}</p>
              <p className="text-[var(--muted)]">
                <a href={CONTACT_MAILTO} className="font-medium text-[var(--navy)] underline-offset-2 hover:underline">
                  {CONTACT_EMAIL}
                </a>
              </p>
            </div>
          ) : null}
        </div>
      </section>
      <SiteFooter />
    </main>
  );
}
