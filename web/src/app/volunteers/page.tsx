"use client";

import Link from "next/link";
import { LegalDisclaimer } from "@/components/LegalDisclaimer";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { useAuth } from "@/lib/auth";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";
import { useI18n } from "@/lib/i18n";

const faqItems = [
  {
    q: "成为志愿者需要什么条件？",
    a: "需要能用中文沟通，并愿意按流程回电协助求助者。注册账号后填写志愿者资料即可申请。",
  },
  {
    q: "志愿者需要提供法律意见吗？",
    a: "不需要。志愿者协助整理情况与正式报警流程，不提供法律建议。",
  },
  {
    q: "紧急情况怎么处理？",
    a: "生命或人身安全受到威胁时，请立即拨打 911。本平台不替代紧急救援。",
  },
  {
    q: "一定能帮求助者成功立案吗？",
    a: "不能保证。我们尽力协助准备与报警，但是否立案由警方决定。",
  },
];

export default function VolunteersRecruitmentPage() {
  const { user, loading } = useAuth();
  const { t } = useI18n();
  const ctaHref = !loading && user ? "/volunteer" : "/login?next=/volunteer";

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-8 pb-16 pt-4 sm:space-y-10 sm:py-12">
        <div className="space-y-3">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-3xl sm:text-4xl">志愿者招募</h1>
          <p className="text-base leading-8 text-[var(--muted)] sm:text-[1.05rem]">
            杰财帮助在美华人用中文说明情况，并由志愿者协助报警与求助。报案由受害人本人提交或签字。欢迎加入，让语言不再成为障碍。
          </p>
        </div>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">使命</h2>
          <p className="leading-8 text-[var(--muted)]">
            我们希望每一位在美华人都能用母语把事情说清楚，并在志愿者协助下对接正规报警流程。平台简洁、可及，让求助不再因语言而卡住。
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">如何运作</h2>
          <ol className="list-decimal space-y-3 pl-5 leading-8 text-[var(--muted)]">
            <li>求助者用中文描述发生了什么，并留下联系电话。</li>
            <li>志愿者在工作台认领请求，回电核实细节。</li>
            <li>{t("volunteersStep3")}</li>
          </ol>
        </section>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">志愿者职责</h2>
          <ul className="list-disc space-y-2 pl-5 leading-8 text-[var(--muted)]">
            <li>及时回应新的求助请求，尽快回电。</li>
            <li>对案件细节严格保密，不对外传播。</li>
            <li>仅通过本平台提供的工具沟通与记录。</li>
            <li>及时更新请求状态与跟进备注。</li>
          </ul>
        </section>

        <section className="space-y-3">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">边界与限制</h2>
          <ul className="list-disc space-y-2 pl-5 leading-8 text-[var(--muted)]">
            <li>本平台不提供法律意见。</li>
            <li>志愿者协助不替代警方或正式执法程序。</li>
            <li>我们不保证案件一定能成功立案或被警方受理。</li>
          </ul>
        </section>

        <section className="rounded-xl border border-[rgba(180,35,24,0.25)] bg-[rgba(180,35,24,0.06)] p-4 sm:p-5">
          <h2 className="text-lg font-bold text-[var(--danger)] sm:text-xl">紧急情况</h2>
          <p className="mt-2 leading-8 text-[var(--navy)]">
            若你或他人正处于危险中，请立即拨打 <strong>911</strong>。不要等待平台回电。
          </p>
        </section>

        <LegalDisclaimer className="rounded-xl border border-[var(--line)] bg-[var(--bg)] px-4 py-3" />

        <section className="space-y-4">
          <h2 className="text-xl font-bold text-[var(--navy)] sm:text-2xl">常见问题</h2>
          <div className="panel space-y-4 p-5 sm:p-6 leading-7">
            {faqItems.map((item) => (
              <div key={item.q}>
                <p className="font-semibold text-[var(--navy)]">{item.q}</p>
                <p className="mt-1 text-[var(--muted)]">{item.a}</p>
              </div>
            ))}
          </div>
        </section>

        <section className="space-y-4 rounded-xl border border-[var(--line)] bg-white p-5 sm:p-6">
          <h2 className="text-xl font-bold text-[var(--navy)]">准备加入？</h2>
          <p className="leading-7 text-[var(--muted)]">
            登录后填写志愿者资料，即可进入互助工作台。请先阅读本页职责与限制。
          </p>
          <Link href={ctaHref} className="btn-primary inline-flex w-full justify-center sm:w-auto">
            {t("volunteersApplyCta")} →
          </Link>
          {hasContactEmail ? (
            <p className="text-sm leading-7 text-[var(--muted)]">
              联系我们：{" "}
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
