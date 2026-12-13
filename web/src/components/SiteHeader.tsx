"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { BrandMark } from "@/components/BrandMark";
import { UserAvatarMenu } from "@/components/UserAvatarMenu";
import { useAuth } from "@/lib/auth";
import { CONTACT_MAILTO, hasContactEmail } from "@/lib/contact";
import { useI18n } from "@/lib/i18n";

function LanguageSelect({
  className = "",
  compact = false,
}: {
  className?: string;
  compact?: boolean;
}) {
  const { t, locale, availableLocales, setLocale } = useI18n();
  return (
    <label
      className={`inline-flex items-center gap-1 rounded-lg border border-[var(--line)] bg-white px-2.5 py-1.5 text-sm text-[var(--navy)] ${className}`}
    >
      <span
        className={`text-[var(--muted)] ${
          compact && locale === "en" ? "hidden xl:inline" : ""
        }`}
      >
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

export function SiteHeader() {
  const pathname = usePathname();
  // Remount on navigation so hamburger / avatar menus reset without setState-in-effect.
  return <SiteHeaderBar key={pathname} pathname={pathname} />;
}

function SiteHeaderBar({ pathname }: { pathname: string }) {
  const router = useRouter();
  const { user, logout } = useAuth();
  const { t, locale } = useI18n();
  const [open, setOpen] = useState(false);
  const [avatarOpen, setAvatarOpen] = useState(false);
  const [avatarCloseSignal, setAvatarCloseSignal] = useState(0);

  // Hamburger below xl (prior EN overlap fix). Volunteers add a workspace item, so they
  // keep the hamburger at every width. EN desktop bar omits FAQ/privacy/profile (footer + avatar).
  const showWorkspace = Boolean(user?.isVolunteer);
  const desktopNav = showWorkspace ? "hidden" : "xl:flex";
  const untilDesktop = showWorkspace ? "" : "xl:hidden";

  const nav = [
    { href: "/", label: t("navHome"), active: pathname === "/" },
    { href: "/about", label: t("navAbout"), active: pathname === "/about" },
    {
      href: "/volunteers",
      label: t("navVolunteer"),
      active: pathname === "/volunteers",
    },
    ...(showWorkspace
      ? [
          {
            href: "/volunteer/dashboard",
            label: t("navVolunteerWorkspace"),
            active: pathname === "/volunteer" || pathname.startsWith("/volunteer/"),
          },
        ]
      : []),
    ...(user
      ? [{ href: "/help/mine", label: t("navMyHelp"), active: pathname === "/help/mine" }]
      : []),
    ...(user
      ? [{ href: "/profile", label: t("profile"), active: pathname === "/profile" }]
      : []),
    ...(user?.isAdmin
      ? [
          {
            href: "/admin/volunteers",
            label: t("adminNav"),
            active: pathname.startsWith("/admin/"),
          },
        ]
      : []),
    { href: "/faq", label: t("navFaq"), active: pathname === "/faq" },
    { href: "/privacy", label: t("navPrivacy"), active: pathname === "/privacy" },
  ];

  const barNav =
    locale === "en"
      ? nav.filter(
          (item) =>
            item.href !== "/faq" &&
            item.href !== "/privacy" &&
            item.href !== "/profile" &&
            !item.href.startsWith("/admin"),
        )
      : nav;

  const loginHref = `/login?next=${encodeURIComponent(pathname || "/")}`;

  useEffect(() => {
    if (!open) return;
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.body.style.overflow = prev;
    };
  }, [open]);

  const badgeFull = t("betaBadge");
  const badgeShort = t("betaBadgeShort");

  function onAvatarOpenChange(next: boolean) {
    setAvatarOpen(next);
    if (next) setOpen(false);
  }

  return (
    <header
      className={`sticky top-[var(--test-mode-banner-height)] border-b border-[var(--line)] bg-white/95 backdrop-blur-sm ${
        avatarOpen ? "z-[70]" : "z-50"
      }`}
    >
      <div className="shell flex min-w-0 items-center justify-between gap-2 py-3 sm:gap-3 sm:py-4 xl:items-end">
        <div className="flex min-w-0 max-w-[min(100%,12.5rem)] flex-1 flex-col items-start gap-1 sm:max-w-[18rem] xl:max-w-[22rem] xl:flex-none">
          <span className="inline-flex max-w-full shrink-0 items-center rounded-full border border-[rgba(242,101,34,0.35)] bg-[rgba(242,101,34,0.1)] px-1.5 py-0.5 text-[10px] font-semibold leading-none tracking-tight text-[var(--accent-deep)] sm:px-2 sm:text-[11px] xl:px-2.5 xl:text-xs">
            <span className="xl:hidden">{badgeShort}</span>
            <span className="hidden xl:inline">{badgeFull}</span>
          </span>
          <Link href="/" className="flex min-w-0 max-w-full items-center gap-2 sm:gap-2.5">
            <BrandMark className="h-8 w-8 shrink-0 sm:h-9 sm:w-9 xl:h-10 xl:w-10" />
            <span className="min-w-0">
              <span className="brand block truncate text-sm leading-tight sm:text-base xl:text-lg">
                {locale === "en" ? t("brand") : `${t("brandLatin")} ${t("brand")}`}
              </span>
              <span className="mt-0.5 hidden truncate text-xs text-[var(--muted)] sm:block">
                {t("partnerTagline")}
              </span>
            </span>
          </Link>
        </div>

        <nav className={`hidden min-w-0 shrink items-center gap-2.5 xl:gap-4 ${desktopNav}`}>
          {barNav.map((item) => (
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

        <div className={`hidden shrink-0 items-center gap-2 ${desktopNav}`}>
          <LanguageSelect compact />
          <Link
            href="/memorial"
            className="whitespace-nowrap rounded-lg border border-[var(--line)] bg-white px-3 py-1.5 text-sm font-semibold text-[var(--navy)] hover:border-[var(--accent)] hover:text-[var(--accent)]"
          >
            {t("memorial")}
          </Link>
          {hasContactEmail ? (
            <a href={CONTACT_MAILTO} className="btn-primary text-sm">
              {t("contact")}
            </a>
          ) : null}
          {user?.isAdmin && (
            <Link
              href="/admin/volunteers"
              className="whitespace-nowrap rounded-lg border border-[var(--line)] bg-white px-3 py-1.5 text-sm font-semibold text-[var(--navy)] hover:border-[var(--accent)] hover:text-[var(--accent)]"
            >
              审核
            </Link>
          )}
          {user ? (
            <UserAvatarMenu
              key={`desktop-avatar-${avatarCloseSignal}`}
              compact
              onOpenChange={onAvatarOpenChange}
            />
          ) : (
            <Link href={loginHref} className="btn-ghost px-2 py-1 text-sm">
              {t("login")}
            </Link>
          )}
        </div>

        <div className={`flex shrink-0 items-center gap-1.5 sm:gap-2 ${untilDesktop}`}>
          {user ? (
            <UserAvatarMenu
              key={`mobile-avatar-${avatarCloseSignal}`}
              compact
              onOpenChange={onAvatarOpenChange}
            />
          ) : (
            <Link
              href={loginHref}
              className="btn-ghost shrink-0 px-1.5 py-1 text-sm whitespace-nowrap"
            >
              {t("login")}
            </Link>
          )}
          <button
            type="button"
            className="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-lg border border-[var(--line)] bg-white text-[var(--navy)]"
            aria-expanded={open}
            aria-controls="mobile-nav"
            aria-label={open ? "关闭菜单" : "打开菜单"}
            onClick={() => {
              setOpen((v) => {
                const next = !v;
                if (next) {
                  setAvatarOpen(false);
                  setAvatarCloseSignal((n) => n + 1);
                }
                return next;
              });
            }}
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
      </div>

      {open && (
        <div id="mobile-nav" className={`border-t border-[var(--line)] bg-white ${untilDesktop}`}>
          <nav className="shell flex flex-col gap-1 py-3">
            {nav.map((item) => (
              <Link
                key={`${item.label}-${item.href}`}
                href={item.href}
                className="rounded-lg px-3 py-3 text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
                data-active={item.active ? "true" : "false"}
                onClick={() => setOpen(false)}
              >
                {item.label}
              </Link>
            ))}
            <Link
              href="/memorial"
              className="rounded-lg px-3 py-3 text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
              onClick={() => setOpen(false)}
            >
              {t("memorial")}
            </Link>
            <div className="mt-2 flex flex-col gap-3 border-t border-[var(--line)] px-3 pt-4">
              <LanguageSelect className="w-full justify-between" />
              {hasContactEmail ? (
                <a
                  href={CONTACT_MAILTO}
                  className="btn-primary w-full"
                  onClick={() => setOpen(false)}
                >
                  {t("contact")}
                </a>
              ) : null}
              {user?.isAdmin && (
                <Link
                  href="/admin/volunteers"
                  className="rounded-lg px-3 py-3 text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
                  onClick={() => setOpen(false)}
                >
                  志愿者审核
                </Link>
              )}
              {user ? (
                <button
                  type="button"
                  className="rounded-lg px-3 py-3 text-left text-base font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
                  onClick={() => {
                    setOpen(false);
                    logout();
                    router.push("/");
                  }}
                >
                  {t("logout")}
                </button>
              ) : (
                <Link
                  href={loginHref}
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
