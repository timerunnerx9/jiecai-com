import type { Metadata } from "next";
import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = {
  title: "服务条款",
  description: "杰财网服务条款：志愿者协助说明、免责与使用约定。",
};

export default function TermsPage() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-3xl flex-1 space-y-4 py-12">
        <Link href="/" className="text-sm text-[var(--muted)]">
          ← 返回
        </Link>
        <h1 className="brand text-4xl">服务条款</h1>
        <div className="space-y-4 leading-8 text-[var(--muted)]">
          <p>
            杰财网由志愿者协助求助者用中文整理情况，并对接正规报警流程。使用本站即表示你理解并同意以下约定。
          </p>
          <p>
            本平台不替代当地紧急救援或官方执法部门。危急情况请先拨打当地紧急电话（如 911）。
          </p>
          <p>
            我们不保证一定能成功立案或获得警方受理。志愿者尽力协助，但不构成法律代理或官方服务承诺。
          </p>
          <p>
            请如实描述情况。恶意滥用、骚扰志愿者或提交虚假信息的，我们可能拒绝协助并保留相关记录以保护社区安全。
          </p>
        </div>
      </section>
      <SiteFooter />
    </main>
  );
}
