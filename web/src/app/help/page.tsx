"use client";

import { FormEvent, useEffect, useState } from "react";
import Link from "next/link";
import { SiteHeader } from "@/components/SiteHeader";
import { VoiceDictation } from "@/components/VoiceDictation";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import {
  demoWeChatOpenId,
  fetchWeChatStatus,
  wechatLoginStartURL,
  type WeChatStatus,
} from "@/lib/wechat";

export default function HelpPage() {
  const { user, token, setSession } = useAuth();
  const [story, setStory] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [contactName, setContactName] = useState("");
  const [wechatName, setWechatName] = useState("");
  const [showWechat, setShowWechat] = useState(false);
  const [error, setError] = useState("");
  const [doneId, setDoneId] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [wechatBusy, setWechatBusy] = useState(false);
  const [wechat, setWechat] = useState<WeChatStatus>({ enabled: true, mode: "demo" });

  useEffect(() => {
    fetchWeChatStatus().then(setWechat);
  }, []);

  useEffect(() => {
    if (user?.name && !contactName) {
      setContactName(user.name);
    }
  }, [user, contactName]);

  async function loginWithWeChatDemo(e: FormEvent) {
    e.preventDefault();
    setError("");
    setWechatBusy(true);
    try {
      const nickname = wechatName.trim() || "微信用户";
      const res = await api.wechat({
        name: nickname,
        openId: demoWeChatOpenId(nickname),
      });
      setSession(res.token, res.user);
      setContactName(res.user.name);
      setShowWechat(false);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "微信登录失败");
    } finally {
      setWechatBusy(false);
    }
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      const req = await api.createHelp(
        {
          story: story.trim(),
          phone: phone.trim(),
          email: email.trim() || undefined,
          contactName: contactName.trim() || undefined,
        },
        token,
      );
      setDoneId(req.id);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "提交失败");
    } finally {
      setSubmitting(false);
    }
  }

  if (doneId) {
    return (
      <main>
        <SiteHeader />
        <section className="shell max-w-2xl space-y-6 py-16">
          <div className="panel rise p-8">
            <p className="brand text-4xl text-[var(--ok)]">已收到</p>
            <p className="mt-4 leading-7 text-[var(--muted)]">
              志愿者会尽快回电核实情况，并协助您准备正式报警材料。请保持电话畅通。
            </p>
            <p className="mt-3 text-sm text-[var(--muted)]">请求编号：{doneId}</p>
            <Link href="/" className="btn-primary mt-8 inline-flex">
              返回首页
            </Link>
          </div>
        </section>
      </main>
    );
  }

  return (
    <main>
      <SiteHeader />
      <section className="shell max-w-2xl space-y-6 pb-20 pt-4">
        <div className="rise space-y-2">
          <Link href="/" className="text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-4xl">说明发生了什么</h1>
          <p className="text-[var(--muted)]">
            无需注册。可打字或语音口述，电话必填以便回电。也可微信登录。
          </p>
        </div>

        <div className="rise rise-delay rounded-2xl border border-[var(--line)] bg-white/70 p-4">
          {user?.authProvider === "wechat" ? (
            <p className="text-sm text-[var(--muted)]">
              已微信登录为 <span className="font-medium text-[var(--ink)]">{user.name}</span>
            </p>
          ) : wechat.mode === "oauth" ? (
            <div className="flex flex-wrap items-center justify-between gap-3">
              <p className="text-sm text-[var(--muted)]">可选：微信扫码登录</p>
              <button
                type="button"
                className="btn-secondary"
                onClick={() => {
                  window.location.href = wechatLoginStartURL("/help");
                }}
              >
                微信登录
              </button>
            </div>
          ) : showWechat ? (
            <form className="flex flex-col gap-3 sm:flex-row sm:items-end" onSubmit={loginWithWeChatDemo}>
              <label className="block flex-1 space-y-2 text-sm">
                <span>微信昵称</span>
                <input
                  className="field"
                  value={wechatName}
                  onChange={(e) => setWechatName(e.target.value)}
                  placeholder="您的微信昵称"
                  required
                />
              </label>
              <div className="flex gap-2">
                <button type="submit" className="btn-primary" disabled={wechatBusy}>
                  {wechatBusy ? "登录中…" : "微信登录"}
                </button>
                <button
                  type="button"
                  className="btn-secondary"
                  onClick={() => setShowWechat(false)}
                >
                  取消
                </button>
              </div>
            </form>
          ) : (
            <div className="flex flex-wrap items-center justify-between gap-3">
              <p className="text-sm text-[var(--muted)]">可选：用微信昵称快速登录</p>
              <button type="button" className="btn-secondary" onClick={() => setShowWechat(true)}>
                微信登录
              </button>
            </div>
          )}
        </div>

        <form className="panel rise rise-delay space-y-6 p-6 sm:p-8" onSubmit={onSubmit}>
          <div className="space-y-2">
            <label className="text-sm font-medium">事情经过</label>
            <VoiceDictation value={story} onChange={setStory} />
          </div>

          <label className="block space-y-2 text-sm">
            <span>
              电话号码 <span className="text-[var(--danger)]">*</span>
            </span>
            <input
              className="field"
              required
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="+1 ..."
            />
          </label>

          <label className="block space-y-2 text-sm">
            <span>姓名（可选）</span>
            <input
              className="field"
              value={contactName}
              onChange={(e) => setContactName(e.target.value)}
              placeholder="方便称呼"
            />
          </label>

          <label className="block space-y-2 text-sm">
            <span>邮箱（可选）</span>
            <input
              className="field"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="可选"
            />
          </label>

          {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

          <button type="submit" className="btn-primary" disabled={submitting}>
            {submitting ? "提交中…" : "提交求助"}
          </button>
        </form>
      </section>
    </main>
  );
}
