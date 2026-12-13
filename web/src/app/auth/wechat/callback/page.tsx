"use client";

import { Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { SiteHeader } from "@/components/SiteHeader";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";

function WeChatCallbackInner() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { setSession } = useAuth();
  const [error, setError] = useState("");

  useEffect(() => {
    const err = searchParams.get("error");
    const token = searchParams.get("token");
    const next = searchParams.get("next") || "/";

    if (err) {
      setError(err);
      return;
    }
    if (!token) {
      setError("缺少登录凭证");
      return;
    }

    api
      .me(token)
      .then(({ user, volunteerStatus, isAdmin }) => {
        setSession(token, {
          ...user,
          volunteerStatus: (volunteerStatus as typeof user.volunteerStatus) || "",
          isAdmin: Boolean(isAdmin),
        });
        router.replace(next.startsWith("/") ? next : "/");
      })
      .catch(() => {
        setError("登录校验失败，请重试");
      });
  }, [searchParams, setSession, router]);

  return (
    <section className="shell max-w-lg space-y-4 py-16">
      {error ? (
        <div className="panel p-8">
          <p className="brand text-3xl text-[var(--danger)]">微信登录失败</p>
          <p className="mt-3 text-[var(--muted)]">{error}</p>
          <Link href="/login" className="btn-primary mt-6 inline-flex">
            返回登录
          </Link>
        </div>
      ) : (
        <p className="text-[var(--muted)]">正在完成微信登录…</p>
      )}
    </section>
  );
}

export default function WeChatCallbackPage() {
  return (
    <main>
      <SiteHeader />
      <Suspense fallback={<p className="shell py-16 text-[var(--muted)]">加载中…</p>}>
        <WeChatCallbackInner />
      </Suspense>
    </main>
  );
}
