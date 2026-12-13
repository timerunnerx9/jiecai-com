"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import type { HelpRequest } from "@/lib/types";

const statusLabel: Record<string, string> = {
  new: "新请求",
  contacted: "已联系",
  in_progress: "协助中",
  resolved: "已完成",
};

export default function VolunteerDashboardPage() {
  const router = useRouter();
  const { user, token, loading } = useAuth();
  const [items, setItems] = useState<HelpRequest[]>([]);
  const [selected, setSelected] = useState<HelpRequest | null>(null);
  const [notes, setNotes] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    try {
      const res = await api.listHelp(token);
      setItems(res.items || []);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "加载失败");
    }
  }, [token]);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/");
      return;
    }
    if (!loading && user && !user.isVolunteer) {
      router.replace("/volunteer");
    }
  }, [loading, user, router]);

  useEffect(() => {
    if (user?.isVolunteer && token) {
      load();
    }
  }, [user, token, load]);

  async function updateStatus(status: string) {
    if (!token || !selected) return;
    setBusy(true);
    setError("");
    try {
      const updated = await api.updateHelp(token, selected.id, {
        status,
        notes: notes.trim(),
      });
      setSelected(updated);
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "更新失败");
    } finally {
      setBusy(false);
    }
  }

  if (loading || !user) {
    return (
      <main>
        <SiteHeader />
        <p className="shell py-20 text-[var(--muted)]">加载中…</p>
      </main>
    );
  }

  return (
    <main>
      <SiteHeader />
      <section className="shell space-y-6 pb-20 pt-4">
        <div className="rise flex flex-wrap items-end justify-between gap-4">
          <div>
            <Link href="/" className="text-sm text-[var(--muted)]">
              ← 返回
            </Link>
            <h1 className="brand mt-2 text-4xl">志愿者仪表盘</h1>
            <p className="mt-2 text-[var(--muted)]">
              查看求助 → 回电核实 → 协助正式报警
            </p>
          </div>
          <button type="button" className="btn-secondary" onClick={load}>
            刷新
          </button>
        </div>

        {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

        <div className="grid gap-6 lg:grid-cols-[1fr_1.1fr]">
          <div className="panel rise rise-delay overflow-hidden">
            <div className="border-b border-[var(--line)] px-5 py-4 font-medium">
              求助列表（{items.length}）
            </div>
            <ul className="divide-y divide-[var(--line)]">
              {items.length === 0 && (
                <li className="px-5 py-10 text-[var(--muted)]">暂无求助</li>
              )}
              {items.map((item) => (
                <li key={item.id}>
                  <button
                    type="button"
                    className={`w-full px-5 py-4 text-left transition hover:bg-white/70 ${
                      selected?.id === item.id ? "bg-white" : ""
                    }`}
                    onClick={() => {
                      setSelected(item);
                      setNotes(item.notes || "");
                    }}
                  >
                    <div className="flex items-center justify-between gap-3">
                      <span className="font-medium">
                        {item.contactName || "匿名求助者"}
                      </span>
                      <span className="status-pill">
                        {statusLabel[item.status] || item.status}
                      </span>
                    </div>
                    <p className="mt-2 line-clamp-2 text-sm text-[var(--muted)]">
                      {item.story}
                    </p>
                    <p className="mt-2 text-xs text-[var(--muted)]">
                      {new Date(item.createdAt).toLocaleString("zh-CN")}
                    </p>
                  </button>
                </li>
              ))}
            </ul>
          </div>

          <div className="panel rise rise-delay-2 p-6">
            {!selected ? (
              <p className="py-16 text-center text-[var(--muted)]">
                选择左侧一条请求查看详情
              </p>
            ) : (
              <div className="space-y-5">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <h2 className="brand text-3xl">
                    {selected.contactName || "匿名求助者"}
                  </h2>
                  <span className="status-pill">
                    {statusLabel[selected.status] || selected.status}
                  </span>
                </div>

                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="rounded-2xl bg-white/80 p-4">
                    <p className="text-xs text-[var(--muted)]">回电号码</p>
                    <a
                      className="mt-1 block text-lg font-medium text-[var(--accent)]"
                      href={`tel:${selected.phone}`}
                    >
                      {selected.phone}
                    </a>
                  </div>
                  <div className="rounded-2xl bg-white/80 p-4">
                    <p className="text-xs text-[var(--muted)]">邮箱</p>
                    <p className="mt-1">{selected.email || "未提供"}</p>
                  </div>
                </div>

                <div>
                  <p className="mb-2 text-sm font-medium">事情描述</p>
                  <div className="whitespace-pre-wrap rounded-2xl bg-white/80 p-4 leading-7">
                    {selected.story}
                  </div>
                </div>

                <label className="block space-y-2 text-sm">
                  <span>志愿者备注</span>
                  <textarea
                    className="field min-h-28 resize-y"
                    value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder="核实要点、警局联系结果等"
                  />
                </label>

                <div className="flex flex-wrap gap-2">
                  <button
                    type="button"
                    className="btn-secondary"
                    disabled={busy}
                    onClick={() => updateStatus("contacted")}
                  >
                    标记已联系
                  </button>
                  <button
                    type="button"
                    className="btn-secondary"
                    disabled={busy}
                    onClick={() => updateStatus("in_progress")}
                  >
                    协助中
                  </button>
                  <button
                    type="button"
                    className="btn-primary"
                    disabled={busy}
                    onClick={() => updateStatus("resolved")}
                  >
                    标记完成
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </section>
    </main>
  );
}
