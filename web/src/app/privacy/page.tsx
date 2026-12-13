import type { Metadata } from "next";
import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";

export const metadata: Metadata = {
  title: "安全与隐私",
  description: "杰财网如何收集与使用求助所需信息，以及紧急情况提醒。",
};

export default function PrivacyPage() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-4 py-12">
        <Link href="/" className="text-sm text-[var(--muted)]">
          ← 返回
        </Link>
        <h1 className="brand text-4xl">安全与隐私</h1>
        <p className="leading-8 text-[var(--muted)]">
          我们只收集协助求助所必需的信息（如电话与事件描述），用于志愿者回电与跟进。不会公开出售你的个人信息。紧急情况请先拨打当地紧急电话。
        </p>
        {hasContactEmail ? (
          <p className="leading-8 text-[var(--muted)]">
            联系我们：{" "}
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
