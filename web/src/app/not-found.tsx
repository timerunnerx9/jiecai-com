import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export default function NotFound() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell flex flex-1 flex-col items-center justify-center gap-4 py-16 text-center">
        <p className="text-sm font-semibold tracking-wide text-[var(--accent-deep)]">404</p>
        <h1 className="brand text-3xl sm:text-4xl">页面未找到</h1>
        <p className="max-w-md text-[var(--muted)]">
          链接可能已失效，或页面地址有误。你可以回到首页继续求助或了解志愿者服务。
        </p>
        <Link href="/" className="btn-primary mt-2">
          返回首页
        </Link>
      </section>
      <SiteFooter />
    </main>
  );
}
