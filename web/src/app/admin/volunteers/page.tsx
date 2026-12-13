"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";
import type { Volunteer } from "@/lib/types";
import { stateLabel } from "@/lib/us-states";
import { formatVolunteerLanguages } from "@/lib/volunteer-languages";

const statusLabel: Record<string, string> = {
  pending: "待审核",
  approved: "已通过",
  rejected: "未通过",
};

export default function AdminVolunteersPage() {
  const router = useRouter();
  const { t } = useI18n();
  const { user, token, loading } = useAuth();
  const [status, setStatus] = useState("pending");
  const [items, setItems] = useState<Volunteer[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    try {
      const res = await api.listAdminVolunteers(token, status);
      setItems(res.items || []);
      setError("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "加载失败");
    }
  }, [token, status]);

  useEffect(() => {
    if (loading) return;
    if (!user) {
      router.replace("/login?next=/admin/volunteers");
      return;
    }
    if (!user.isAdmin) {
      router.replace("/");
    }
  }, [loading, user, router]);

  useEffect(() => {
    if (user?.isAdmin && token) {
      load();
    }
  }, [user, token, load]);

  async function setVolunteerStatus(id: string, action: "approve" | "reject") {
    if (!token) return;
    setBusy(true);
    setError("");
    try {
      if (action === "approve") {
        await api.approveVolunteer(token, id);
      } else {
        await api.rejectVolunteer(token, id);
      }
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

  if (!user.isAdmin) {
    return null;
  }

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell flex-1 space-y-4 pb-10 pt-3 sm:space-y-6 sm:pb-16 sm:pt-4">
        <div className="rise space-y-2">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← {t("back")}
          </Link>
          <h1 className="brand text-3xl sm:text-4xl">{t("adminVolunteersTitle")}</h1>
          <p className="text-sm text-[var(--muted)] sm:text-base">
            审核通过后，志愿者才能查看求助信息。{t("adminVolunteersHint")}
          </p>
        </div>

        <div className="panel rise flex flex-wrap items-center gap-3 p-3 sm:p-4">
          <label className="flex items-center gap-2 text-sm">
            <span className="text-[var(--muted)]">状态</span>
            <select
              className="field w-auto"
              value={status}
              onChange={(e) => setStatus(e.target.value)}
            >
              <option value="pending">待审核</option>
              <option value="approved">已通过</option>
              <option value="rejected">未通过</option>
              <option value="all">全部</option>
            </select>
          </label>
          <button type="button" className="btn-secondary" onClick={load} disabled={busy}>
            {t("adminRefresh")}
          </button>
        </div>

        {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

        <ul className="space-y-3">
          {items.length === 0 && (
            <li className="panel p-6 text-sm text-[var(--muted)]">{t("adminEmpty")}</li>
          )}
          {items.map((v) => {
            const langLabel = formatVolunteerLanguages(v);
            return (
              <li key={v.userId} className="panel rise space-y-3 p-4 sm:p-5">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <h2 className="text-lg font-semibold text-[var(--navy)]">{v.fullName}</h2>
                      <span className="status-pill">
                        {statusLabel[v.status || ""] || v.status || "未知"}
                      </span>
                    </div>
                    <p className="text-sm text-[var(--muted)]">
                      {[v.state ? stateLabel(v.state) || v.state : "", v.city].filter(Boolean).join(" · ")}
                    </p>
                    <p className="text-sm text-[var(--muted)]">
                      {v.phone}
                      {v.email ? ` · ${v.email}` : ""}
                    </p>
                    {langLabel && (
                      <p className="text-sm text-[var(--navy)]">
                        <span className="text-[var(--muted)]">{t("adminLanguages")}：</span>
                        {langLabel}
                      </p>
                    )}
                    {v.bio && <p className="text-sm text-[var(--navy)]">{v.bio}</p>}
                  </div>
                  <div className="flex flex-wrap gap-2">
                    {v.status !== "approved" && (
                      <button
                        type="button"
                        className="btn-primary"
                        disabled={busy}
                        onClick={() => setVolunteerStatus(v.userId, "approve")}
                      >
                        通过
                      </button>
                    )}
                    {v.status !== "rejected" && (
                      <button
                        type="button"
                        className="btn-secondary"
                        disabled={busy}
                        onClick={() => setVolunteerStatus(v.userId, "reject")}
                      >
                        拒绝
                      </button>
                    )}
                  </div>
                </div>
              </li>
            );
          })}
        </ul>
      </section>
      <SiteFooter />
    </main>
  );
}
