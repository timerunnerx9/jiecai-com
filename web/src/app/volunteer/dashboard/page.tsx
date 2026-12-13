"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { HelpStageStepper, adjacentStage } from "@/components/HelpStageStepper";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";
import type { HelpRequest, RequestNote, Volunteer, VolunteerStats } from "@/lib/types";
import { stateLabel, US_STATES } from "@/lib/us-states";
import { formatVolunteerLanguages } from "@/lib/volunteer-languages";

const statusLabel: Record<string, string> = {
  new: "新求助",
  contacted: "已联系",
  in_progress: "协助中",
  resolved: "已完成",
  closed: "已结案",
  cancelled: "已取消",
};

function asNotes(notes: HelpRequest["notes"]): RequestNote[] {
  if (!notes) return [];
  if (Array.isArray(notes)) return notes;
  return [];
}

function daysLabel(days?: number) {
  if (days == null) return "";
  if (days === 0) return "今天";
  if (days === 1) return "已过 1 天";
  return `已过 ${days} 天`;
}

export default function VolunteerWorkspacePage() {
  const router = useRouter();
  const { t } = useI18n();
  const { user, token, loading } = useAuth();
  const [items, setItems] = useState<HelpRequest[]>([]);
  const [selected, setSelected] = useState<HelpRequest | null>(null);
  const [stats, setStats] = useState<VolunteerStats | null>(null);
  const [meVolunteer, setMeVolunteer] = useState<Volunteer | null>(null);
  const [noteDraft, setNoteDraft] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confidentialityNeeded, setConfidentialityNeeded] = useState(false);
  const [confidentialityChecked, setConfidentialityChecked] = useState(false);
  const [filingOpen, setFilingOpen] = useState(false);
  const [filingNote, setFilingNote] = useState("");
  const [filingReportNo, setFilingReportNo] = useState("");

  const [q, setQ] = useState("");
  const [status, setStatus] = useState("all");
  const [stateFilter, setStateFilter] = useState("all");
  const [sort, setSort] = useState("newest");
  const [page, setPage] = useState(1);
  const [pages, setPages] = useState(1);
  const [total, setTotal] = useState(0);

  const load = useCallback(async () => {
    if (!token) return;
    try {
      const [list, nextStats, profile] = await Promise.all([
        api.listHelp(token, {
          q,
          status,
          state: stateFilter === "all" ? undefined : stateFilter,
          sort,
          page,
          pageSize: 8,
        }),
        api.volunteerStats(token),
        api.volunteerMe(token).catch(() => null),
      ]);
      setItems(list.items || []);
      setPages(list.pages || 1);
      setTotal(list.total || 0);
      setStats(nextStats);
      if (profile) {
        setMeVolunteer(profile);
        setConfidentialityNeeded(!profile.confidentialityAcceptedAt);
      }
      if (selected) {
        const still = (list.items || []).find((i) => i.id === selected.id);
        if (still) {
          const detail = await api.getHelp(token, selected.id);
          setSelected(detail);
        }
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 403 && err.message.includes("保密")) {
        setConfidentialityNeeded(true);
        return;
      }
      setError(err instanceof ApiError ? err.message : "加载失败");
    }
  }, [token, q, status, stateFilter, sort, page, selected]);

  const vettingStatus = user?.volunteerStatus || "";
  const isApproved = user?.isVolunteer && vettingStatus === "approved";
  const isPending = user?.isVolunteer && vettingStatus === "pending";
  const isRejected = user?.isVolunteer && vettingStatus === "rejected";

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/login?next=/volunteer/dashboard");
      return;
    }
    if (!loading && user && !user.isVolunteer) {
      router.replace("/volunteer");
    }
  }, [loading, user, router]);

  useEffect(() => {
    // Only approved volunteers may load help-request PII.
    if (isApproved && token) {
      load();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- refresh on filter/page changes only
  }, [isApproved, token, q, status, stateFilter, sort, page]);

  async function openDetail(item: HelpRequest) {
    if (!token) return;
    setBusy(true);
    setError("");
    try {
      const detail = await api.getHelp(token, item.id);
      setSelected(detail);
      setNoteDraft("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "加载详情失败");
    } finally {
      setBusy(false);
    }
  }

  async function updateStatus(nextStatus: string) {
    if (!token || !selected) return;
    setBusy(true);
    setError("");
    try {
      const updated = await api.updateHelp(token, selected.id, { status: nextStatus });
      setSelected(updated);
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "更新失败");
    } finally {
      setBusy(false);
    }
  }

  async function updateStage(
    nextStage: string,
    extra?: { confirmationNote?: string; policeReportNumber?: string },
  ) {
    if (!token || !selected) return;
    const current = selected.stage || "received";
    if (nextStage === "filed_police" && current !== "filed_police" && !extra?.confirmationNote?.trim()) {
      setFilingNote("");
      setFilingReportNo("");
      setFilingOpen(true);
      return;
    }
    setBusy(true);
    setError("");
    try {
      const updated = await api.updateHelpStage(token, selected.id, {
        stage: nextStage,
        confirmationNote: extra?.confirmationNote,
        policeReportNumber: extra?.policeReportNumber,
      });
      setSelected(updated);
      setFilingOpen(false);
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "更新进度失败");
    } finally {
      setBusy(false);
    }
  }

  async function acceptConfidentiality() {
    if (!token || !confidentialityChecked) return;
    setBusy(true);
    setError("");
    try {
      const profile = await api.acceptConfidentiality(token);
      setMeVolunteer(profile);
      setConfidentialityNeeded(false);
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "提交失败");
    } finally {
      setBusy(false);
    }
  }

  async function joinCase() {
    if (!token || !selected) return;
    setBusy(true);
    setError("");
    try {
      const updated = await api.joinHelp(token, selected.id);
      setSelected(updated);
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "加入失败");
    } finally {
      setBusy(false);
    }
  }

  async function submitNote(e: FormEvent) {
    e.preventDefault();
    if (!token || !selected || !noteDraft.trim()) return;
    setBusy(true);
    setError("");
    try {
      const updated = await api.addHelpNote(token, selected.id, noteDraft.trim());
      setSelected(updated);
      setNoteDraft("");
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "备注失败");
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

  // Wait for /me enrichment before deciding; avoid flashing 待审核 for approved accounts.
  if (user.isVolunteer && !vettingStatus) {
    return (
      <main>
        <SiteHeader />
        <p className="shell py-20 text-[var(--muted)]">加载中…</p>
      </main>
    );
  }

  if (isApproved && confidentialityNeeded) {
    return (
      <main className="flex min-h-screen flex-col">
        <SiteHeader />
        <section className="shell flex-1 space-y-4 pb-10 pt-3 sm:pb-16 sm:pt-4">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <div className="panel rise max-w-xl space-y-4 p-6 sm:p-8">
            <h1 className="brand text-3xl sm:text-4xl">{t("confidentialityTitle")}</h1>
            <p className="text-sm leading-7 text-[var(--muted)] sm:text-base">{t("confidentialityLead")}</p>
            <p className="text-sm leading-7 text-[var(--navy)]">{t("confidentialityItems")}</p>
            <label className="flex items-start gap-3 text-sm leading-6">
              <input
                type="checkbox"
                className="mt-1 h-4 w-4 shrink-0 accent-[var(--accent)]"
                checked={confidentialityChecked}
                onChange={(e) => setConfidentialityChecked(e.target.checked)}
              />
              <span>{t("confidentialityAccept")}</span>
            </label>
            {error && <p className="text-sm text-[var(--danger)]">{error}</p>}
            <button
              type="button"
              className="btn-primary w-full sm:w-auto"
              disabled={busy || !confidentialityChecked}
              onClick={acceptConfidentiality}
            >
              {t("confidentialityContinue")}
            </button>
          </div>
        </section>
        <SiteFooter />
      </main>
    );
  }

  if (isPending || isRejected) {
    return (
      <main className="flex min-h-screen flex-col">
        <SiteHeader />
        <section className="shell flex-1 space-y-4 pb-10 pt-3 sm:pb-16 sm:pt-4">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <div className="panel rise max-w-xl space-y-3 p-6 sm:p-8">
            <p className="status-pill w-fit">{isPending ? "待审核" : "未通过"}</p>
            <h1 className="brand text-3xl sm:text-4xl">
              {isPending ? "志愿者资格审核中" : "志愿者申请未通过"}
            </h1>
            <p className="text-sm text-[var(--muted)] sm:text-base">
              {isPending
                ? "你的申请已提交。审核通过前无法查看求助内容或联系方式，请耐心等待管理员审核。"
                : "本次申请未通过审核，因此无法访问求助信息。如有疑问请联系平台管理员。"}
            </p>
          </div>
        </section>
        <SiteFooter />
      </main>
    );
  }

  const notes = asNotes(selected?.notes);
  const isAssignee =
    !!user && !!selected?.participants?.some((p) => p.userId === user.id);
  const canMutate = isAssignee || Boolean(user?.isAdmin);
  const currentStage = selected?.stage || "received";
  const prevStage = adjacentStage(currentStage, -1);
  const nextStage = adjacentStage(currentStage, 1);

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell flex-1 space-y-4 pb-10 pt-3 sm:space-y-6 sm:pb-16 sm:pt-4">
        <div className={`rise flex flex-wrap items-end justify-between gap-3 ${selected ? "hidden lg:flex" : ""}`}>
          <div className="min-w-0">
            <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
              ← 返回
            </Link>
            <h1 className="brand mt-1 text-3xl sm:mt-2 sm:text-4xl">互助工作台</h1>
            <p className="mt-2 text-sm text-[var(--muted)] sm:text-base">一起跟进求助、留言协作、协助报案</p>
            {meVolunteer && (
              <p className="mt-2 text-sm text-[var(--navy)]">
                <span className="text-[var(--muted)]">{t("workspaceLanguages")}：</span>
                {formatVolunteerLanguages(meVolunteer) || "—"}
                <Link
                  href="/profile"
                  className="ml-2 font-semibold text-[var(--accent)] underline-offset-2 hover:underline"
                >
                  {t("workspaceEditLanguages")}
                </Link>
              </p>
            )}
          </div>
          <button type="button" className="btn-secondary w-full sm:w-auto" onClick={load}>
            刷新
          </button>
        </div>

        {stats && (
          <div className={`rise rise-delay grid grid-cols-2 gap-2 sm:gap-3 lg:grid-cols-4 ${selected ? "hidden lg:grid" : ""}`}>
            {[
              ["我参与的", stats.joinedCount],
              ["进行中", stats.activeCount],
              ["已完成", stats.resolvedCount],
              ["我的备注", stats.notesCount],
            ].map(([label, value]) => (
              <div key={String(label)} className="panel px-3 py-3 sm:px-4">
                <p className="text-xs text-[var(--muted)]">{label}</p>
                <p className="mt-1 text-xl font-bold text-[var(--navy)] sm:text-2xl">{value}</p>
              </div>
            ))}
          </div>
        )}

        <div className={`panel rise rise-delay space-y-3 p-3 sm:p-4 ${selected ? "hidden lg:block" : ""}`}>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <input
              className="field sm:col-span-2"
              value={q}
              onChange={(e) => {
                setPage(1);
                setQ(e.target.value);
              }}
              placeholder="搜索编号、姓名、电话、内容…"
            />
            <select
              className="field"
              value={status}
              onChange={(e) => {
                setPage(1);
                setStatus(e.target.value);
              }}
            >
              <option value="all">全部状态</option>
              <option value="new">新求助</option>
              <option value="contacted">已联系</option>
              <option value="in_progress">协助中</option>
              <option value="resolved">已完成</option>
            </select>
            <select
              className="field"
              value={stateFilter}
              onChange={(e) => {
                setPage(1);
                setStateFilter(e.target.value);
              }}
            >
              <option value="all">全部州</option>
              {US_STATES.map((s) => (
                <option key={s.code} value={s.code}>
                  {s.zh} ({s.code})
                </option>
              ))}
            </select>
            <select
              className="field sm:col-span-2 lg:col-span-4"
              value={sort}
              onChange={(e) => {
                setPage(1);
                setSort(e.target.value);
              }}
            >
              <option value="newest">最新优先</option>
              <option value="oldest">最早优先</option>
              <option value="status">按状态</option>
            </select>
          </div>
          <p className="text-sm text-[var(--muted)]">共 {total} 条 · 第 {page}/{pages} 页</p>
        </div>

        {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

        <div className="grid gap-6 lg:grid-cols-[1fr_1.15fr]">
          <div className={`panel overflow-hidden ${selected ? "hidden lg:block" : ""}`}>
            <div className="border-b border-[var(--line)] px-4 py-3 font-medium sm:px-5 sm:py-4">求助列表</div>
            <ul className="divide-y divide-[var(--line)]">
              {items.length === 0 && (
                <li className="px-4 py-10 text-[var(--muted)] sm:px-5">没有匹配的求助</li>
              )}
              {items.map((item) => (
                <li key={item.id}>
                  <button
                    type="button"
                    className={`w-full px-4 py-4 text-left transition hover:bg-[var(--bg)] sm:px-5 ${
                      selected?.id === item.id ? "bg-[var(--bg)]" : ""
                    }`}
                    onClick={() => openDetail(item)}
                  >
                    <div className="flex items-start justify-between gap-3">
                      <span className="min-w-0 font-semibold text-[var(--navy)]">
                        <span className="block truncate">
                          {item.shortId || item.id.slice(0, 8)} · {item.contactName || "匿名求助者"}
                        </span>
                      </span>
                      <span className="status-pill shrink-0">{statusLabel[item.status] || item.status}</span>
                    </div>
                    <p className="mt-2 line-clamp-2 text-sm text-[var(--muted)]">{item.story}</p>
                    {item.piiMasked && (
                      <p className="mt-1 text-xs text-[var(--accent-deep)]">{t("piiMaskedHint")}</p>
                    )}
                    <p className="mt-2 text-xs text-[var(--muted)]">
                      {item.state ? `${stateLabel(item.state)} · ` : ""}
                      {new Date(item.createdAt).toLocaleString("zh-CN")} · {daysLabel(item.daysOpen)}
                    </p>
                  </button>
                </li>
              ))}
            </ul>
            <div className="flex items-center justify-between gap-2 border-t border-[var(--line)] px-3 py-3 sm:px-4">
              <button
                type="button"
                className="btn-secondary px-3 text-sm sm:px-4"
                disabled={page <= 1 || busy}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
              >
                上一页
              </button>
              <span className="text-sm text-[var(--muted)]">
                {page} / {pages}
              </span>
              <button
                type="button"
                className="btn-secondary px-3 text-sm sm:px-4"
                disabled={page >= pages || busy}
                onClick={() => setPage((p) => p + 1)}
              >
                下一页
              </button>
            </div>
          </div>

          <div className={`panel p-4 sm:p-6 ${selected ? "" : "hidden lg:block"}`}>
            {!selected ? (
              <p className="py-16 text-center text-[var(--muted)]">选择左侧一条求助查看详情</p>
            ) : (
              <div className="space-y-5">
                <button
                  type="button"
                  className="inline-flex min-h-10 items-center text-sm text-[var(--muted)] lg:hidden"
                  onClick={() => setSelected(null)}
                >
                  ← 返回列表
                </button>
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0">
                    <p className="text-sm font-semibold text-[var(--accent)]">
                      请求编号 {selected.shortId || selected.id}
                    </p>
                    <h2 className="brand mt-1 text-2xl sm:text-3xl">
                      {selected.contactName || "匿名求助者"}
                    </h2>
                    <p className="mt-1 text-sm text-[var(--muted)]">
                      {selected.state ? `${stateLabel(selected.state)}${selected.city ? ` · ${selected.city}` : ""} · ` : ""}
                      创建于 {new Date(selected.createdAt).toLocaleString("zh-CN")} ·{" "}
                      {daysLabel(selected.daysOpen)}
                    </p>
                  </div>
                  <span className="status-pill">
                    {statusLabel[selected.status] || selected.status}
                  </span>
                </div>

                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="rounded-xl bg-[var(--bg)] p-4">
                    <p className="text-xs text-[var(--muted)]">回电号码</p>
                    {selected.piiMasked ? (
                      <p className="mt-1 text-lg font-medium text-[var(--navy)]">{selected.phone}</p>
                    ) : (
                      <a className="mt-1 block text-lg font-medium text-[var(--accent)]" href={`tel:${selected.phone}`}>
                        {selected.phone}
                      </a>
                    )}
                  </div>
                  <div className="rounded-xl bg-[var(--bg)] p-4">
                    <p className="text-xs text-[var(--muted)]">邮箱</p>
                    <p className="mt-1">{selected.email || "未提供"}</p>
                  </div>
                </div>
                {selected.piiMasked && (
                  <p className="text-sm text-[var(--muted)]">{t("piiJoinForFull")}</p>
                )}

                <div>
                  <p className="mb-2 text-sm font-medium">事情描述</p>
                  <div className="whitespace-pre-wrap rounded-xl bg-[var(--bg)] p-4 leading-7">
                    {selected.story}
                  </div>
                </div>

                <HelpStageStepper
                  stage={selected.stage}
                  status={selected.status}
                  stageEvents={selected.stageEvents}
                  createdAt={selected.createdAt}
                />

                <div className="grid grid-cols-1 gap-2 sm:flex sm:flex-wrap">
                  {canMutate ? (
                    <>
                      <button
                        type="button"
                        className="btn-secondary w-full sm:w-auto"
                        disabled={busy || !prevStage}
                        onClick={() => prevStage && updateStage(prevStage)}
                      >
                        {t("stageStepBack")}
                      </button>
                      <button
                        type="button"
                        className="btn-primary w-full sm:w-auto"
                        disabled={busy || !nextStage}
                        onClick={() => nextStage && updateStage(nextStage)}
                      >
                        {t("stageAdvance")}
                      </button>
                    </>
                  ) : (
                    <p className="text-sm text-[var(--muted)]">{t("stageJoinToUpdate")}</p>
                  )}
                </div>

                <div>
                  <div className="mb-2 flex flex-wrap items-center justify-between gap-3">
                    <p className="text-sm font-medium">协作志愿者</p>
                    <button type="button" className="btn-secondary w-full text-sm sm:w-auto" disabled={busy} onClick={joinCase}>
                      我可以帮忙
                    </button>
                  </div>
                  {(selected.participants || []).length === 0 ? (
                    <p className="text-sm text-[var(--muted)]">还没有志愿者加入</p>
                  ) : (
                    <div className="flex flex-wrap gap-2">
                      {(selected.participants || []).map((p) => (
                        <span key={p.userId} className="status-pill">
                          {p.fullName}
                        </span>
                      ))}
                    </div>
                  )}
                </div>

                <div>
                  <p className="mb-2 text-sm font-medium">协作备注</p>
                  <div className="space-y-3">
                    {notes.length === 0 && (
                      <p className="text-sm text-[var(--muted)]">还没有备注，写下核实要点吧</p>
                    )}
                    {notes.map((n) => (
                      <div key={n.id} className="rounded-xl border border-[var(--line)] bg-white p-3">
                        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--muted)]">
                          <span className="font-semibold text-[var(--navy)]">{n.volunteerName}</span>
                          <span>{new Date(n.createdAt).toLocaleString("zh-CN")}</span>
                        </div>
                        <p className="mt-2 whitespace-pre-wrap text-sm leading-6">{n.body}</p>
                      </div>
                    ))}
                  </div>
                  <form className="mt-3 space-y-3" onSubmit={submitNote}>
                    <textarea
                      className="field min-h-24 resize-y"
                      value={noteDraft}
                      onChange={(e) => setNoteDraft(e.target.value)}
                      placeholder="添加备注：回电情况、证据、下一步…"
                    />
                    <button type="submit" className="btn-primary w-full sm:w-auto" disabled={busy || !noteDraft.trim()}>
                      添加备注
                    </button>
                  </form>
                </div>

                {filingOpen && (
                  <div className="space-y-3 rounded-xl border border-[var(--line)] bg-[var(--bg)] p-4">
                    <p className="font-semibold text-[var(--navy)]">{t("stageFiledPoliceConfirmTitle")}</p>
                    <p className="text-sm leading-6 text-[var(--muted)]">{t("stageFiledPoliceConfirmHint")}</p>
                    <label className="block space-y-2 text-sm">
                      <span>{t("stageFiledPoliceConfirmNote")}</span>
                      <textarea
                        className="field min-h-20 resize-y"
                        value={filingNote}
                        onChange={(e) => setFilingNote(e.target.value)}
                      />
                    </label>
                    <label className="block space-y-2 text-sm">
                      <span>{t("stageFiledPoliceReportNo")}</span>
                      <input
                        className="field"
                        value={filingReportNo}
                        onChange={(e) => setFilingReportNo(e.target.value)}
                      />
                    </label>
                    <div className="flex flex-wrap gap-2">
                      <button
                        type="button"
                        className="btn-primary w-full sm:w-auto"
                        disabled={busy || !filingNote.trim()}
                        onClick={() =>
                          updateStage("filed_police", {
                            confirmationNote: filingNote.trim(),
                            policeReportNumber: filingReportNo.trim() || undefined,
                          })
                        }
                      >
                        {t("stageFiledPoliceConfirmSubmit")}
                      </button>
                      <button
                        type="button"
                        className="btn-secondary w-full sm:w-auto"
                        disabled={busy}
                        onClick={() => setFilingOpen(false)}
                      >
                        {t("back")}
                      </button>
                    </div>
                  </div>
                )}

                <div className="grid grid-cols-1 gap-2 sm:flex sm:flex-wrap">
                  <button type="button" className="btn-secondary w-full sm:w-auto" disabled={busy || !canMutate} onClick={() => updateStatus("contacted")}>
                    标记已联系
                  </button>
                  <button type="button" className="btn-secondary w-full sm:w-auto" disabled={busy || !canMutate} onClick={() => updateStatus("in_progress")}>
                    协助中
                  </button>
                  <button type="button" className="btn-secondary w-full sm:w-auto" disabled={busy || !canMutate} onClick={() => updateStatus("closed")}>
                    标记结案
                  </button>
                  <button type="button" className="btn-secondary w-full sm:w-auto" disabled={busy || !canMutate} onClick={() => updateStatus("cancelled")}>
                    标记取消
                  </button>
                  <button type="button" className="btn-primary w-full sm:w-auto" disabled={busy || !canMutate} onClick={() => updateStatus("resolved")}>
                    标记完成
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </section>
      <SiteFooter />
    </main>
  );
}
