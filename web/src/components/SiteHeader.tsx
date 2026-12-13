"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { BrandMark } from "@/components/BrandMark";
import { UserAvatarMenu } from "@/components/UserAvatarMenu";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";

export function SiteHeader() {
  const pathname = usePathname();
  const { user } = useAuth();
  const { t, locale, availableLocales, setLocale } = useI18n();
  const [open, setOpen] = useState(false);

  // Public recruitment stays at /volunteers; signed-in users go to signup/workspace.
  const volunteerHref = user
    ? user.isVolunteer
      ? "/volunteer/dashboard"
      : "/volunteer"
    : "/volunteers";

  const nav = [
    { href: "/", label: t("navHome"), active: pathname === "/" },
    { href: "/about", label: t("navAbout"), active: pathname === "/about" },
    {
      href: volunteerHref,
      label: t("navVolunteer"),
      active:
        pathname === "/volunteers" ||
        pathname === "/volunteer" ||
        pathname.startsWith("/volunteer/"),
    },
    ...(user
      ? [{ href: "/help/mine", label: t("navMyHelp"), active: pathname === "/help/mine" }]
      : []),
    { href: "/faq", label: t("navFaq"), active: pathname === "/faq" },
    { href: "/privacy", label: t("navPrivacy"), active: pathname === "/privacy" },
  ];

  useEffect(() => {
    setOpen(false);
  }, [pathname]);

  useEffect(() => {
    if (!open) return;
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.body.style.overflow = prev;
    };
  }, [open]);

  function LanguageSelect({ className = "", compact = false }: { className?: string; compact?: boolean }) {
    return (
      <label
        className={`inline-flex items-center gap-1 rounded-lg border border-[var(--line)] bg-white px-2.5 py-1.5 text-sm text-[var(--navy)] ${className}`}
      >
        <span className={`text-[var(--muted)] ${compact && locale === "en" ? "hidden xl:inline" : ""}`}>
          {t("language")}
        </span>
        <select
          className="bg-transparent font-semibold outline-none"
          value={locale}
          onChange={(e) => setLocale(e.target.value as "zh" | "en")}
          aria-label={t("language")}
        >
          {availableLocales.map((item) => (
            <option key={item.code} value={item.code} disabled={!item.enabled}>
              {item.label}
              {!item.enabled ? ` (${t("comingSoon")})` : ""}
            </option>
          ))}
        </select>
      </label>
    );
  }

  return (
    <header className="sticky top-0 z-40 border-b border-[var(--line)] bg-white/95 backdrop-blur-sm">
      <div className="shell flex items-center justify-between gap-3 py-3 sm:py-4 lg:items-end">
        <div className="flex min-w-0 items-center gap-2 sm:gap-2.5 lg:flex-col lg:items-start lg:gap-1">
          <span className="inline-flex shrink-0 items-center whitespace-nowrap rounded-full border border-[rgba(242,101,34,0.35)] bg-[rgba(242,101,34,0.1)] px-2 py-0.5 text-[11px] font-semibold leading-none text-[var(--accent-deep)] sm:px-2.5 sm:text-xs">
            {t("betaBadge")}
          </span>
          <Link href="/" className="flex min-w-0 max-w-full items-center gap-2.5 sm:gap-3">
            <BrandMark className="h-9 w-9 shrink-0 sm:h-10 sm:w-10" />
            <span className="min-w-0">
              <span className="brand block truncate text-base leading-tight sm:text-lg">
                {t("brandLatin")} {t("brand")}
              </span>
              <span className="mt-0.5 hidden truncate text-xs text-[var(--muted)] sm:block">
                {t("partnerTagline")}
              </span>
            </span>
          </Link>
        </div>

        <nav className="hidden shrink-0 items-center gap-3 lg:flex xl:gap-5">
          {nav.map((item) => (
            <Link
              key={`${item.label}-${item.href}`}
              href={item.href}
              className="nav-link whitespace-nowrap"
              data-active={item.active ? "true" : "false"}
            >
              {item.label}
            </Link>
          ))}
        </nav>

        <div className="hidden shrink-0 items-center gap-2 lg:flex">
          <LanguageSelect compact />
          <Link
            href="/memorial"
            className="whitespace-nowrap rounded-lg border border-[var(--line)] bg-white px-3 py-1.5 text-sm font-semibold text-[var(--navy)] hover:border-[var(--accent)] hover:text-[var(--accent)]"
          >
            {t("memorial")}
          </Link>
          <a href="mailto:hello@jiecai.com" className="btn-primary text-sm">
            {t("contact")}
          </a>
          {user?.isAdmin && (
            <Link
              href="/admin/volunteers"
              className="whitespace-nowrap rounded-lg border border-[var(--line)] bg-white px-3 py-1.5 text-sm font-semibold text-[var(--navy)] hover:border-[var(--accent)] hover:text-[var(--accent)]"
            >
              审核
            </Link>
          )}
          {user ? (
            <UserAvatarMenu compact />
          ) : (
            <Link
              href={`/login?next=${encodeURIComponent(pathname || "/")}`}
              className="btn-ghost px-2 py-1 text-sm"
            >
              {t("login")}
            </Link>
          )}
        </div>

        <button
          type="button"
          className="inline-flex h-11 w-11 items-center justify-center rounded-lg border border-[var(--line)] bg-white text-[var(--navy)] lg:hidden"
          aria-expanded={open}
          aria-controls="mobile-nav"
          aria-label={open ? "关闭菜单" : "打开菜单"}
          onClick={() => setOpen((v) => !v)}
        >
          <span className="sr-only">{open ? "关闭菜单" : "打开菜单"}</span>
          <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2">
            {open ? (
              <path d="M6 6l12 12M18 6L6 18" strokeLinecap="round" />
            ) : (
              <>
                <path d="M4 7h16" strokeLinecap="round" />
                <path d="M4 12h16" strokeLinecap="round" />
                <path d="M4 17h16" strokeLinecap="round" />
              </>
            )}
          </svg>
        </button>
      </div>

      {open && (
        <div
          id="mobile-nav"
          className="border-t border-[var(--line)] bg-white lg:hidden"
        >
          <nav className="shell flex flex-col gap-1 py-3">
            {nav.map((item) => (
              <Link
                key={`${item.label}-${item.href}`}
                href={item.href}
                className="rounded-lg px-3 py-3 text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
                data-active={item.active ? "true" : "false"}
              >
                {item.label}
              </Link>
            ))}
            <Link
              href="/memorial"
              className="rounded-lg px-3 py-3 text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
            >
              {t("memorial")}
            </Link>
            <div className="mt-2 flex flex-col gap-3 border-t border-[var(--line)] px-3 pt-4">
              <LanguageSelect className="w-full justify-between" />
              <a href="mailto:hello@jiecai.com" className="btn-primary w-full">
                {t("contact")}
              </a>
              {user?.isAdmin && (
                <Link
                  href="/admin/volunteers"
                  className="rounded-lg px-3 py-3 text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
                >
                  志愿者审核
                </Link>
              )}
              {user ? (
                <UserAvatarMenu onNavigate={() => setOpen(false)} />
              ) : (
                <Link
                  href={`/login?next=${encodeURIComponent(pathname || "/")}`}
                  className="btn-secondary w-full"
                  onClick={() => setOpen(false)}
                >
                  {t("login")}
                </Link>
              )}
            </div>
          </nav>
        </div>
      )}
    </header>
  );
}
