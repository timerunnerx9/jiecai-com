"use client";

import { FormEvent, Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import {
  demoWeChatOpenId,
  fetchWeChatStatus,
  wechatLoginStartURL,
  type WeChatStatus,
} from "@/lib/wechat";

type Mode = "login" | "register";
type Method = "wechat" | "email" | "phone" | "google";

function LoginForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const next = searchParams.get("next") || "/";
  const { setSession } = useAuth();
  const [mode, setMode] = useState<Mode>("login");
  const [method, setMethod] = useState<Method>("wechat");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [wechat, setWechat] = useState<WeChatStatus>({ enabled: true, mode: "demo" });

  useEffect(() => {
    fetchWeChatStatus().then(setWechat);
  }, []);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      if (method === "wechat") {
        if (wechat.mode === "oauth") {
          window.location.href = wechatLoginStartURL(next);
          return;
        }
        const nickname = name.trim() || "微信用户";
        const res = await api.wechat({
          name: nickname,
          openId: demoWeChatOpenId(nickname),
        });
        setSession(res.token, res.user);
        router.push(next);
        return;
      }

      if (method === "google") {
        const googleEmail = email.trim() || "demo.user@gmail.com";
        const res = await api.google({
          name: name.trim() || "Google 用户",
          email: googleEmail,
        });
        setSession(res.token, res.user);
        router.push(next);
        return;
      }

      const payload = {
        name: name.trim() || "用户",
        email: method === "email" ? email.trim() : undefined,
        phone: method === "phone" ? phone.trim() : undefined,
        password,
      };

      const res =
        mode === "register"
          ? await api.register(payload)
          : await api.login({
              email: payload.email,
              phone: payload.phone,
              password,
            });
      setSession(res.token, res.user);
      router.push(next);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "登录失败");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="panel rise p-6 sm:p-8">
      <div className="mb-6 flex gap-2">
        <button
          type="button"
          className={`btn-secondary flex-1 ${mode === "login" ? "ring-2 ring-[var(--accent)]" : ""}`}
          onClick={() => setMode("login")}
        >
          登录
        </button>
        <button
          type="button"
          className={`btn-secondary flex-1 ${mode === "register" ? "ring-2 ring-[var(--accent)]" : ""}`}
          onClick={() => setMode("register")}
        >
          注册
        </button>
      </div>

      <div className="mb-5 flex flex-wrap gap-2">
        {(
          [
            ["wechat", "微信"],
            ["email", "邮箱"],
            ["phone", "电话"],
            ["google", "Google"],
          ] as const
        ).map(([key, label]) => (
          <button
            key={key}
            type="button"
            className={`btn-ghost border border-[var(--line)] px-4 py-2 ${
              method === key ? "bg-white text-[var(--ink)]" : ""
            }`}
            onClick={() => setMethod(key)}
          >
            {label}
          </button>
        ))}
      </div>

      <form className="space-y-4" onSubmit={onSubmit}>
        {method === "wechat" && wechat.mode === "demo" && (
          <>
            <label className="block space-y-2 text-sm">
              <span>微信昵称</span>
              <input
                className="field"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="您的微信昵称"
                required
              />
            </label>
            <p className="text-sm leading-6 text-[var(--muted)]">
              当前为演示登录（无需微信开放平台）。以后有 AppID 后可自动切换为正式扫码。
            </p>
          </>
        )}

        {method === "wechat" && wechat.mode === "oauth" && (
          <p className="text-sm leading-6 text-[var(--muted)]">
            将跳转微信开放平台扫码登录。
          </p>
        )}

        {method === "google" && (
          <>
            <label className="block space-y-2 text-sm">
              <span>姓名</span>
              <input
                className="field"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="怎么称呼您"
              />
            </label>
            <label className="block space-y-2 text-sm">
              <span>Google 邮箱（演示）</span>
              <input
                className="field"
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="you@gmail.com"
              />
            </label>
          </>
        )}

        {mode === "register" && method !== "wechat" && method !== "google" && (
          <label className="block space-y-2 text-sm">
            <span>姓名</span>
            <input
              className="field"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="怎么称呼您"
            />
          </label>
        )}

        {method === "email" && (
          <label className="block space-y-2 text-sm">
            <span>邮箱</span>
            <input
              className="field"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@email.com"
            />
          </label>
        )}

        {method === "phone" && (
          <label className="block space-y-2 text-sm">
            <span>电话</span>
            <input
              className="field"
              required
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="+1 555 000 0000"
            />
          </label>
        )}

        {method !== "google" && method !== "wechat" && (
          <label className="block space-y-2 text-sm">
            <span>密码</span>
            <input
              className="field"
              type="password"
              required
              minLength={6}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="至少 6 位"
            />
          </label>
        )}

        {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

        <button type="submit" className="btn-primary w-full" disabled={submitting}>
          {method === "wechat"
            ? wechat.mode === "oauth"
              ? "微信扫码登录"
              : "微信登录"
            : method === "google"
              ? "使用 Google 继续"
              : mode === "login"
                ? "登录进入"
                : "创建账号"}
        </button>
      </form>
    </div>
  );
}

export default function LoginPage() {
  return (
    <main>
      <SiteHeader />
      <section className="shell max-w-lg space-y-6 pb-20 pt-4">
        <div className="rise space-y-2">
          <Link href="/" className="text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-4xl">登录后继续</h1>
          <p className="text-[var(--muted)]">支持微信、邮箱、电话或 Google</p>
        </div>
        <Suspense fallback={<p className="text-[var(--muted)]">加载中…</p>}>
          <LoginForm />
        </Suspense>
      </section>
    </main>
  );
}
