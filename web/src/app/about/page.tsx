import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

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
            杰财帮助在美华人用中文说明情况，并由志愿者协助完成正式报警与求助。平台简洁、可及，让语言不再成为障碍。
          </p>
          <p>
            梁杰财的案件是那最后一片雪花，我们都认识到如果我们不发声就没有人会为我们发声，如果我们不团结就没有我们。让我们的声音被听见是第一步，不用再害怕麻烦。
          </p>
        </div>
      </section>
      <SiteFooter />
    </main>
  );
}
