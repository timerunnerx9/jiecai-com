"use client";

import Link from "next/link";
import { SiteHeader } from "@/components/SiteHeader";
import { useAuth } from "@/lib/auth";

export default function LandingPage() {
  const { user, loading } = useAuth();

  const volunteerHref = !loading && user ? "/volunteer" : "/login?next=/volunteer";
  const helpHref = "/help";

  return (
    <main>
      <SiteHeader />
      <section className="shell space-y-10 pb-12 pt-6">
        <div className="rise max-w-2xl space-y-4">
          <p className="brand text-5xl leading-tight sm:text-6xl md:text-7xl">
            Jiecai
            <span className="mt-2 block text-[var(--accent)]">杰财</span>
          </p>
          <h1 className="max-w-xl text-2xl font-medium leading-relaxed text-[var(--ink)] sm:text-3xl">
            用中文说清楚，志愿者帮你正式报警。
          </h1>
          <p className="text-sm text-[var(--muted)]">纪念梁杰财 · In memory of Jacky Liang</p>
        </div>

        <div className="grid gap-5 md:grid-cols-2">
          <Link href={volunteerHref} className="role-card rise rise-delay">
            <div>
              <h2 className="brand text-3xl">我是志愿者</h2>
              <p className="mt-4 leading-7 text-[var(--muted)]">
                查看求助、回电核实，并协助完成正式报警。
              </p>
            </div>
            <span className="mt-8 text-[var(--accent)]">继续 →</span>
          </Link>

          <Link href={helpHref} className="role-card rise rise-delay-2">
            <div>
              <h2 className="brand text-3xl">我需要帮助</h2>
              <p className="mt-4 leading-7 text-[var(--muted)]">
                用中文打字或语音说明发生了什么，志愿者会回电协助。
              </p>
            </div>
            <span className="mt-8 text-[var(--accent)]">继续 →</span>
          </Link>
        </div>
      </section>
    </main>
  );
}
