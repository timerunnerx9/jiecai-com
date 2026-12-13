"use client";

import { FormEvent, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useI18n, type Locale } from "@/lib/i18n";

function providerLabel(provider: string, locale: Locale): string {
  switch (provider) {
    case "password":
      return locale === "en" ? "Email / phone" : "邮箱 / 电话";
    case "google":
      return "Google";
    case "wechat":
      return locale === "en" ? "WeChat" : "微信";
    default:
      return provider || "—";
  }
}

export default function ProfilePage() {
  const router = useRouter();
  const { user, token, loading, refresh } = useAuth();
  const { t, locale, setLocale, availableLocales } = useI18n();

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [lang, setLang] = useState<Locale>("zh");
  const [error, setError] = useState("");
  const [saved, setSaved] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [passwordError, setPasswordError] = useState("");
  const [passwordSaved, setPasswordSaved] = useState("");
  const [passwordSubmitting, setPasswordSubmitting] = useState(false);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/login?next=/profile");
    }
  }, [loading, user, router]);

  useEffect(() => {
    if (!user) return;
    setName(user.name || "");
    setEmail(user.email || "");
    setPhone(user.phone || "");
    const nextLocale = user.locale === "en" || user.locale === "zh" ? user.locale : locale;
    setLang(nextLocale);
  }, [user, locale]);

  async function onSaveProfile(e: FormEvent) {
    e.preventDefault();
    if (!token) return;
    setError("");
    setSaved("");
    setSubmitting(true);
    try {
      await api.updateMe(token, {
        name: name.trim(),
        email: email.trim() || undefined,
        phone: phone.trim() || undefined,
        locale: lang,
      });
      await refresh();
      setLocale(lang);
      setSaved(t("profileSaved"));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "保存失败");
    } finally {
      setSubmitting(false);
    }
  }

  async function onChangePassword(e: FormEvent) {
    e.preventDefault();
    if (!token) return;
    setPasswordError("");
    setPasswordSaved("");
    if (newPassword !== confirmPassword) {
      setPasswordError(t("profilePasswordMismatch"));
      return;
    }
    setPasswordSubmitting(true);
    try {
      await api.changePassword(token, {
        currentPassword,
        newPassword,
      });
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      setPasswordSaved(t("profilePasswordSaved"));
    } catch (err) {
      setPasswordError(err instanceof ApiError ? err.message : "更新失败");
    } finally {
      setPasswordSubmitting(false);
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

  const canChangePassword = user.authProvider === "password";

  return (
    <main className="flex min-h-full flex-col">
      <SiteHeader />
      <section className="shell max-w-2xl flex-1 space-y-5 pb-10 pt-3 sm:space-y-6 sm:pb-20 sm:pt-4">
        <div className="rise space-y-2">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← {t("back")}
          </Link>
          <h1 className="brand text-3xl sm:text-4xl">{t("profileTitle")}</h1>
          <p className="text-sm text-[var(--muted)] sm:text-base">{t("profileHint")}</p>
        </div>

        <form className="panel rise space-y-4 p-4 sm:p-6 md:p-8" onSubmit={onSaveProfile}>
          <label className="block space-y-2 text-sm">
            <span>{t("profileName")} *</span>
            <input
              className="field"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              autoComplete="name"
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>{t("profileEmail")}</span>
            <input
              className="field"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              autoComplete="email"
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>{t("profilePhone")}</span>
            <input
              className="field"
              inputMode="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              autoComplete="tel"
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>{t("profileLanguage")}</span>
            <select
              className="field"
              value={lang}
              onChange={(e) => setLang(e.target.value as Locale)}
            >
              {availableLocales.map((item) => (
                <option key={item.code} value={item.code} disabled={!item.enabled}>
                  {item.label}
                </option>
              ))}
            </select>
          </label>

          <div className="grid gap-3 rounded-xl border border-[var(--line)] bg-[var(--bg)] p-4 text-sm sm:grid-cols-2">
            <div>
              <p className="text-[var(--muted)]">{t("profileRole")}</p>
              <p className="mt-1 font-semibold text-[var(--navy)]">
                {user.isVolunteer ? t("profileRoleVolunteer") : t("profileRoleUser")}
              </p>
            </div>
            <div>
              <p className="text-[var(--muted)]">{t("profileAuthProvider")}</p>
              <p className="mt-1 font-semibold text-[var(--navy)]">
                {providerLabel(user.authProvider, locale)}
              </p>
            </div>
          </div>

          {error && <p className="text-sm text-[var(--danger)]">{error}</p>}
          {saved && <p className="text-sm text-[var(--ok)]">{saved}</p>}

          <button type="submit" className="btn-primary w-full sm:w-auto" disabled={submitting}>
            {submitting ? "…" : t("profileSave")}
          </button>
        </form>

        <section className="panel rise rise-delay space-y-4 p-4 sm:p-6 md:p-8">
          <h2 className="brand text-xl">{t("profilePassword")}</h2>
          {canChangePassword ? (
            <form className="space-y-4" onSubmit={onChangePassword}>
              <label className="block space-y-2 text-sm">
                <span>{t("profileCurrentPassword")}</span>
                <input
                  className="field"
                  type="password"
                  required
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                  autoComplete="current-password"
                />
              </label>
              <label className="block space-y-2 text-sm">
                <span>{t("profileNewPassword")}</span>
                <input
                  className="field"
                  type="password"
                  required
                  minLength={6}
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  autoComplete="new-password"
                />
              </label>
              <label className="block space-y-2 text-sm">
                <span>{t("profileConfirmPassword")}</span>
                <input
                  className="field"
                  type="password"
                  required
                  minLength={6}
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  autoComplete="new-password"
                />
              </label>
              {passwordError && <p className="text-sm text-[var(--danger)]">{passwordError}</p>}
              {passwordSaved && <p className="text-sm text-[var(--ok)]">{passwordSaved}</p>}
              <button
                type="submit"
                className="btn-secondary w-full sm:w-auto"
                disabled={passwordSubmitting}
              >
                {passwordSubmitting ? "…" : t("profilePasswordSave")}
              </button>
            </form>
          ) : (
            <p className="text-sm text-[var(--muted)]">{t("profilePasswordOAuth")}</p>
          )}
        </section>
      </section>
      <SiteFooter />
    </main>
  );
}
