"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { HelpStageStepper } from "@/components/HelpStageStepper";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import type { HelpRequest } from "@/lib/types";
import { stateLabel } from "@/lib/us-states";

const statusLabel: Record<string, string> = {
  new: "新求助",
  contacted: "已联系",
  in_progress: "协助中",
  resolved: "已完成",
  closed: "已结案",
  cancelled: "已取消",
};

function storyPreview(story: string) {
  const text = story.trim().replace(/\s+/g, " ");
  if (text.length <= 120) return text;
  return `${text.slice(0, 120)}…`;
}

function formatWhen(iso: string) {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export default function MyHelpRequestsPage() {
  const router = useRouter();
  const { user, token, loading } = useAuth();
  const [items, setItems] = useState<HelpRequest[]>([]);
  const [total, setTotal] = useState(0);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    setBusy(true);
    setError("");
    try {
      const res = await api.listMyHelp(token, { page: 1, pageSize: 50 });
      setItems(res.items || []);
      setTotal(res.total || 0);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "加载失败");
    } finally {
      setBusy(false);
    }
  }, [token]);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/login?next=/help/mine");
    }
  }, [loading, user, router]);

  useEffect(() => {
    if (user && token) {
      load();
    }
  }, [user, token, load]);

  if (loading || !user) {
    return (
      <main>
        <SiteHeader />
        <p className="shell py-20 text-[var(--muted)]">加载中…</p>
      </main>
    );
  }

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-2xl flex-1 space-y-5 pb-10 pt-3 sm:space-y-6 sm:pb-16 sm:pt-4">
        <div className="rise space-y-2 sm:space-y-3">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div>
              <h1 className="brand text-3xl leading-tight sm:text-4xl">我的求助</h1>
              <p className="mt-2 text-sm text-[var(--muted)] sm:text-base">
                查看你提交的求助进度。共 {total} 条。
              </p>
            </div>
            <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
              <button type="button" className="btn-secondary" onClick={load} disabled={busy}>
                刷新
              </button>
              <Link href="/help" className="btn-primary text-center">
                提交新求助
              </Link>
            </div>
          </div>
        </div>

        {error && (
          <p className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
            {error}
          </p>
        )}

        {!busy && items.length === 0 && !error && (
          <div className="panel rise p-5 sm:p-8">
            <p className="text-[var(--navy)]">还没有关联到你账号的求助。</p>
            <p className="mt-2 text-sm leading-6 text-[var(--muted)]">
              登录后提交求助，才会出现在这里。无需登录也可以提交，但无法在本页查看。
            </p>
            <Link href="/help" className="btn-primary mt-6 inline-flex">
              去提交求助
            </Link>
          </div>
        )}

        <ul className="space-y-3">
          {items.map((item) => {
            const place = [item.city, item.state ? stateLabel(item.state) : ""]
              .filter(Boolean)
              .join(" · ");
            return (
              <li key={item.id} className="panel rise space-y-4 p-4 sm:p-5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="text-sm font-semibold text-[var(--navy)]">
                    编号 {item.shortId || item.id.slice(0, 8)}
                  </p>
                  <span className="rounded-md bg-[var(--bg)] px-2 py-1 text-xs font-medium text-[var(--navy)]">
                    {statusLabel[item.status] || item.status}
                  </span>
                </div>
                <p className="text-sm leading-6 text-[var(--ink)]">{storyPreview(item.story)}</p>
                <HelpStageStepper
                  stage={item.stage}
                  status={item.status}
                  stageEvents={item.stageEvents}
                  createdAt={item.createdAt}
                />
                <p className="text-xs text-[var(--muted)]">
                  {formatWhen(item.createdAt)}
                  {place ? ` · ${place}` : ""}
                  {item.daysOpen != null ? ` · ${item.daysOpen === 0 ? "今天" : `已过 ${item.daysOpen} 天`}` : ""}
                </p>
              </li>
            );
          })}
        </ul>
      </section>
      <SiteFooter />
    </main>
  );
}
