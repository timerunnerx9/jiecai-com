"use client";

import { FormEvent, Suspense, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { api, friendlyApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";
import type { User } from "@/lib/types";

type Mode = "login" | "register";
type Method = "email" | "phone" | "google";

const allMethods: { key: Method; label: string; hint: string }[] = [
  { key: "email", label: "邮箱", hint: "Email" },
  { key: "phone", label: "电话", hint: "Phone" },
  { key: "google", label: "Google", hint: "快速登录" },
];

/** Short demo credentials shown in the UI (mapped to seeded emails on login). */
const TEST_ACCOUNTS = [
  {
    roleKey: "testAccountsVolunteer" as const,
    identifier: "test",
    password: "test123",
  },
  {
    roleKey: "testAccountsVolunteerSignup" as const,
    identifier: "test2",
    password: "test123",
  },
  {
    roleKey: "testAccountsUser" as const,
    identifier: "user",
    password: "test123",
  },
];

/** Map short login ids (no @) to seeded sandbox emails before /auth/login. */
const DEMO_LOGIN_ALIASES: Record<string, string> = {
  test: "volunteer@jiecai.test",
  test2: "test2@jiecai.test",
  user: "user@jiecai.test",
};

const VOLUNTEER_WORKBENCH = "/volunteer/dashboard";

function resolveLoginEmail(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed.includes("@")) {
    return DEMO_LOGIN_ALIASES[trimmed.toLowerCase()] ?? trimmed;
  }
  return trimmed;
}

/** Same-origin relative path only (blocks //evil, schemes, backslashes). */
function isSafeNextPath(path: string | null): path is string {
  if (!path) return false;
  if (!path.startsWith("/")) return false;
  if (path.startsWith("//")) return false;
  if (path.includes("://") || path.includes("\\")) return false;
  return true;
}

/** Prefer safe ?next=; else volunteer workbench when eligible; else home. */
function resolvePostLoginDestination(nextParam: string | null, user: User): string {
  if (isSafeNextPath(nextParam)) return nextParam;
  if (user.isVolunteer) return VOLUNTEER_WORKBENCH;
  return "/";
}

function LoginForm({ demoAuthEnabled }: { demoAuthEnabled: boolean }) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const nextParam = searchParams.get("next");
  const { setSession, refresh } = useAuth();
  const { t } = useI18n();
  const [mode, setMode] = useState<Mode>("login");
  const [method, setMethod] = useState<Method>("email");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function finishAuth(res: { token: string; user: User }) {
    setSession(res.token, res.user);
    await refresh();
    router.push(resolvePostLoginDestination(nextParam, res.user));
  }

  /** Fill fields and immediately login (demo one-click). */
  async function loginDemoAccount(account: (typeof TEST_ACCOUNTS)[number]) {
    if (submitting) return;
    setMode("login");
    setMethod("email");
    setEmail(account.identifier);
    setPassword(account.password);
    setError("");
    setSubmitting(true);
    try {
      const res = await api.login({
        email: resolveLoginEmail(account.identifier),
        password: account.password,
      });
      await finishAuth(res);
    } catch (err) {
      setError(friendlyApiError(err, "登录失败"));
    } finally {
      setSubmitting(false);
    }
  }

  const methods = useMemo(
    () => allMethods.filter((item) => item.key !== "google" || demoAuthEnabled),
    [demoAuthEnabled],
  );

  useEffect(() => {
    if (!demoAuthEnabled && method === "google") {
      setMethod("email");
    }
  }, [demoAuthEnabled, method]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      if (method === "google") {
        const googleEmail = email.trim();
        if (!googleEmail) {
          setError("请填写 Google 邮箱");
          return;
        }
        const res = await api.google({
          name: name.trim() || "Google 用户",
          email: googleEmail,
        });
        await finishAuth(res);
        return;
      }

      const rawEmail = method === "email" ? email.trim() : undefined;
      const loginEmail =
        mode === "login" && rawEmail ? resolveLoginEmail(rawEmail) : rawEmail;

      const payload = {
        name: name.trim() || "用户",
        email: mode === "login" ? loginEmail : rawEmail,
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
      await finishAuth(res);
    } catch (err) {
      setError(friendlyApiError(err, "登录失败"));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="panel overflow-hidden">
      <div
        className="border-b-2 border-[#7f1d1d] bg-[#fef3c7] px-4 py-3 sm:px-6 sm:py-4"
        role="region"
        aria-label={t("testAccountsHeading")}
      >
        <p className="text-sm font-bold text-[#7f1d1d] sm:text-base">
          {t("testAccountsHeading")}
        </p>
        <ul className="mt-3 space-y-2">
          {TEST_ACCOUNTS.map((account) => (
            <li
              key={account.identifier}
              className="flex flex-col gap-2 rounded-lg border border-[#f59e0b] bg-white px-3 py-2.5 sm:flex-row sm:items-center sm:justify-between sm:gap-3"
            >
              <div className="min-w-0 text-sm text-[var(--navy)]">
                <span className="font-bold">{t(account.roleKey)}</span>
                <span className="mt-0.5 block break-all font-mono text-xs text-[var(--ink)] sm:text-sm">
                  {account.identifier} / {account.password}
                </span>
              </div>
              <button
                type="button"
                className="shrink-0 rounded-lg border-2 border-[#b45309] bg-[#fbbf24] px-3 py-2 text-sm font-bold text-[#7f1d1d] hover:bg-[#f59e0b] disabled:opacity-60"
                disabled={submitting}
                onClick={() => void loginDemoAccount(account)}
              >
                {t("testAccountsFill")}
              </button>
            </li>
          ))}
        </ul>
      </div>

      <div className="grid grid-cols-2 border-b border-[var(--line)]">
        {(
          [
            ["login", "登录"],
            ["register", "注册"],
          ] as const
        ).map(([key, label]) => (
          <button
            key={key}
            type="button"
            className={`py-3.5 text-center text-base font-semibold transition ${
              mode === key
                ? "bg-white text-[var(--accent)] shadow-[inset_0_-3px_0_var(--accent)]"
                : "bg-[var(--bg)] text-[var(--muted)] hover:text-[var(--navy)]"
            }`}
            onClick={() => setMode(key)}
          >
            {label}
          </button>
        ))}
      </div>

      <div className="space-y-5 p-4 sm:space-y-6 sm:p-8">
        <div>
          <p className="mb-3 text-sm font-semibold text-[var(--navy)]">选择登录方式</p>
          <div
            className={`grid gap-2 sm:gap-3 ${
              methods.length > 2 ? "grid-cols-3" : "grid-cols-2"
            }`}
          >
            {methods.map((item) => {
              const active = method === item.key;
              return (
                <button
                  key={item.key}
                  type="button"
                  onClick={() => setMethod(item.key)}
                  className={`rounded-xl border-2 px-1.5 py-3 text-center transition sm:px-2 sm:py-4 ${
                    active
                      ? "border-[var(--accent)] bg-[rgba(242,101,34,0.08)] text-[var(--accent-deep)] shadow-[0_0_0_4px_rgba(242,101,34,0.12)]"
                      : "border-[var(--line)] bg-white text-[var(--navy)] hover:border-[rgba(242,101,34,0.35)]"
                  }`}
                >
                  <span className="block text-sm font-bold sm:text-lg">{item.label}</span>
                  <span
                    className={`mt-1 block text-[10px] sm:text-xs ${
                      active ? "text-[var(--accent-deep)]" : "text-[var(--muted)]"
                    }`}
                  >
                    {item.hint}
                  </span>
                </button>
              );
            })}
          </div>
        </div>

        <form className="space-y-4" onSubmit={onSubmit}>
          {(mode === "register" || method === "google") && (
            <label className="block space-y-2 text-sm font-medium text-[var(--navy)]">
              <span>姓名</span>
              <input
                className="field"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="怎么称呼您"
                autoComplete="name"
              />
            </label>
          )}

          {method === "email" && (
            <label className="block space-y-2 text-sm font-medium text-[var(--navy)]">
              <span>邮箱</span>
              <input
                className="field"
                type="text"
                inputMode="email"
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="you@email.com"
                autoComplete="username"
              />
            </label>
          )}

          {method === "phone" && (
            <label className="block space-y-2 text-sm font-medium text-[var(--navy)]">
              <span>电话</span>
              <input
                className="field"
                required
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                placeholder="+1 555 000 0000"
                autoComplete="tel"
              />
            </label>
          )}

          {method === "google" && (
            <label className="block space-y-2 text-sm font-medium text-[var(--navy)]">
              <span>Google 邮箱</span>
              <input
                className="field"
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="you@example.com"
                autoComplete="email"
              />
              <span className="font-normal text-[var(--muted)]">
                演示登录：填写 Google 邮箱即可继续
              </span>
            </label>
          )}

          {method !== "google" && (
            <label className="block space-y-2 text-sm font-medium text-[var(--navy)]">
              <span>密码</span>
              <input
                className="field"
                type="password"
                required
                minLength={mode === "register" ? 8 : 1}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder={mode === "register" ? "至少 8 位" : "密码"}
                autoComplete={mode === "login" ? "current-password" : "new-password"}
              />
            </label>
          )}

          {error && (
            <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-[var(--danger)]">
              {error}
            </p>
          )}

          <button type="submit" className="btn-primary w-full py-3 text-base" disabled={submitting}>
            {submitting
              ? "请稍候…"
              : method === "google"
                ? "使用 Google 继续"
                : mode === "login"
                  ? "登录进入"
                  : "创建账号"}
          </button>
        </form>

      </div>
    </div>
  );
}

function LoginPageInner() {
  const [demoAuthEnabled, setDemoAuthEnabled] = useState(false);
  const [statusLoaded, setStatusLoaded] = useState(false);

  useEffect(() => {
    let cancelled = false;
    api
      .demoStatus()
      .then((res) => {
        if (!cancelled) {
          setDemoAuthEnabled(Boolean(res.enabled));
        }
      })
      .catch(() => {
        if (!cancelled) {
          setDemoAuthEnabled(false);
        }
      })
      .finally(() => {
        if (!cancelled) {
          setStatusLoaded(true);
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const methodHint = demoAuthEnabled ? "请选择：邮箱 · 电话 · Google" : "请选择：邮箱 · 电话";

  return (
    <>
      <div className="rise space-y-2">
        <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
          ← 返回首页
        </Link>
        <h1 className="brand text-3xl sm:text-4xl">登录后继续</h1>
        <p className="text-sm text-[var(--muted)] sm:text-base">{methodHint}</p>
      </div>
      <div className="rise rise-delay">
        {statusLoaded ? (
          <LoginForm demoAuthEnabled={demoAuthEnabled} />
        ) : (
          <p className="text-[var(--muted)]">加载中…</p>
        )}
      </div>
    </>
  );
}

export default function LoginPage() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell flex w-full max-w-xl flex-1 flex-col justify-center gap-5 py-6 sm:gap-6 sm:py-10">
        <Suspense fallback={<p className="text-[var(--muted)]">加载中…</p>}>
          <LoginPageInner />
        </Suspense>
      </section>
      <SiteFooter />
    </main>
  );
}
