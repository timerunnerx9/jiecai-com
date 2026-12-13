import type { Metadata } from "next";
import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { CONTACT_EMAIL, CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";

export const metadata: Metadata = {
  title: "常见问题",
  description: "杰财网常见问题：求助是否需注册、志愿者做什么、是否保证立案。",
};

export default function FaqPage() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-6 py-12">
        <Link href="/" className="text-sm text-[var(--muted)]">
          ← 返回
        </Link>
        <h1 className="brand text-4xl">常见问题</h1>
        <div className="panel space-y-4 p-6 leading-7">
          <div>
            <p className="font-semibold">求助需要注册吗？</p>
            <p className="text-[var(--muted)]">不需要。留下电话并说明情况即可。</p>
          </div>
          <div>
            <p className="font-semibold">志愿者会做什么？</p>
            <p className="text-[var(--muted)]">回电核实细节，并协助准备正式报警材料。</p>
          </div>
          <div>
            <p className="font-semibold">这是官方报警系统吗？</p>
            <p className="text-[var(--muted)]">不是。我们协助你对接正规报警流程，不替代警方。</p>
          </div>
          <div>
            <p className="font-semibold">一定能成功立案吗？</p>
            <p className="text-[var(--muted)]">
              不能保证。本平台由志愿者提供援助，尽力协助整理情况与正式报警，但不保证一定能成功立案或获得警方受理。
            </p>
          </div>
          {hasContactEmail ? (
            <div>
              <p className="font-semibold">如何联系我们？</p>
              <p className="text-[var(--muted)]">
                发送邮件至{" "}
                <a href={CONTACT_MAILTO} className="font-medium text-[var(--navy)] underline-offset-2 hover:underline">
                  {CONTACT_EMAIL}
                </a>
                。
              </p>
            </div>
          ) : null}
        </div>
      </section>
      <SiteFooter />
    </main>
  );
}
