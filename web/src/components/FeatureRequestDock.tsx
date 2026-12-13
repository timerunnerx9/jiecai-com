"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import type { FeatureRequest } from "@/lib/types";

export function FeatureRequestDock() {
  const { user, token } = useAuth();
  const [open, setOpen] = useState(false);
  const [items, setItems] = useState<FeatureRequest[]>([]);
  const [body, setBody] = useState("");
  const [authorName, setAuthorName] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const res = await api.listFeatureRequests();
      setItems(res.items || []);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (open) load();
  }, [open, load]);

  useEffect(() => {
    if (user?.name) setAuthorName(user.name);
  }, [user]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!body.trim()) {
      setError("请写下你想要的功能");
      return;
    }
    setSubmitting(true);
    setError("");
    try {
      await api.createFeatureRequest(
        {
          body: body.trim(),
          authorName: authorName.trim() || undefined,
        },
        token,
      );
      setBody("");
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "提交失败");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <>
      <button
        type="button"
        className="feature-dock-tab"
        aria-expanded={open}
        aria-controls="feature-request-panel"
        onClick={() => setOpen((v) => !v)}
      >
        <span className="feature-dock-tab-label">{open ? "收起" : "功能建议"}</span>
      </button>

      {open && (
        <div
          id="feature-request-panel"
          className="feature-dock-panel"
          role="dialog"
          aria-label="功能建议"
        >
          <div className="flex items-start justify-between gap-3 border-b border-[var(--line)] px-4 py-3">
            <div>
              <h2 className="text-base font-bold text-[var(--navy)]">功能建议</h2>
              <p className="mt-1 text-xs text-[var(--muted)]">你想看到什么功能？大家都能看、都能加。</p>
            </div>
            <button type="button" className="btn-ghost px-2 py-1 text-sm" onClick={() => setOpen(false)}>
              关闭
            </button>
          </div>

          <div className="flex-1 space-y-3 overflow-y-auto px-4 py-3">
            {loading && <p className="text-sm text-[var(--muted)]">加载中…</p>}
            {!loading && items.length === 0 && (
              <p className="text-sm text-[var(--muted)]">还没有建议，来写第一条吧。</p>
            )}
            {items.map((item) => (
              <article key={item.id} className="rounded-xl border border-[var(--line)] bg-[var(--bg)] p-3">
                <p className="whitespace-pre-wrap text-sm leading-6 text-[var(--ink)]">{item.body}</p>
                <p className="mt-2 text-xs text-[var(--muted)]">
                  {item.authorName || "匿名"} · {new Date(item.createdAt).toLocaleString("zh-CN")}
                </p>
              </article>
            ))}
          </div>

          <form className="space-y-3 border-t border-[var(--line)] px-4 py-3" onSubmit={onSubmit}>
            <textarea
              className="field min-h-24 resize-y text-sm"
              value={body}
              onChange={(e) => setBody(e.target.value)}
              placeholder="例如：希望能按城市筛选志愿者…"
              maxLength={500}
            />
            <input
              className="field text-sm"
              value={authorName}
              onChange={(e) => setAuthorName(e.target.value)}
              placeholder="署名（可选）"
            />
            {error && <p className="text-sm text-[var(--danger)]">{error}</p>}
            <button type="submit" className="btn-primary w-full" disabled={submitting || !body.trim()}>
              {submitting ? "提交中…" : "提交建议"}
            </button>
          </form>
        </div>
      )}
    </>
  );
}
