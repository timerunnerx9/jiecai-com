import type { Metadata } from "next";
import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";

export const metadata: Metadata = {
  title: "关于我们",
  description: "了解杰财网：志愿者协助在美华人用中文对接正规报警流程。",
};

export default function AboutPage() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-6 pb-16 pt-4 sm:py-12">
        <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
          ← 返回
        </Link>
        <h1 className="brand text-3xl sm:text-4xl">关于我们</h1>
        <div className="space-y-5 text-base leading-8 text-[var(--muted)] sm:text-[1.05rem]">
          <p>
            本平台旨在帮助在美华人用中文说明遭遇，由志愿者协助完成正式报警和求助。我们力求简单、易用，让语言不再成为障碍。
          </p>
          <p>
            梁杰财的案件是压垮骆驼的最后一根稻草。它让我们明白：我们不发声，就没有人替我们发声；我们不团结，就没有人站在我们身边。让自己的声音被听见，是第一步。别再怕麻烦，遇到不公和歧视就站出来，维护自己应有的权益。
          </p>
          {hasContactEmail ? (
            <p>
              联系我们：{" "}
              <a href={CONTACT_MAILTO} className="font-medium text-[var(--navy)] underline-offset-2 hover:underline">
                {CONTACT_EMAIL}
              </a>
            </p>
          ) : null}
        </div>
      </section>
      <SiteFooter />
    </main>
  );
}
