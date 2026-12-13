"use client";

import { useEffect, useId, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";
import type { User } from "@/lib/types";

export function userInitials(user: User): string {
  const name = (user.name || "").trim();
  if (!name) {
    const fallback = (user.email || user.phone || "?").trim();
    return fallback.slice(0, 1).toUpperCase();
  }
  const parts = name.split(/\s+/).filter(Boolean);
  if (parts.length >= 2 && /^[\x00-\x7F]+$/.test(name)) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return Array.from(name).slice(0, 2).join("").toUpperCase();
}

type Props = {
  compact?: boolean;
  onNavigate?: () => void;
};

export function UserAvatarMenu({ compact = false, onNavigate }: Props) {
  const router = useRouter();
  const { user, logout } = useAuth();
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const menuId = useId();

  useEffect(() => {
    if (!open) return;
    function onDoc(e: MouseEvent) {
      if (!rootRef.current?.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") setOpen(false);
    }
    document.addEventListener("mousedown", onDoc);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDoc);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  if (!user) return null;

  const initials = userInitials(user);

  return (
    <div ref={rootRef} className={`relative ${compact ? "" : "w-full"}`}>
      <button
        type="button"
        className={`inline-flex items-center gap-2 rounded-full border border-[var(--line)] bg-white text-[var(--navy)] transition hover:border-[var(--accent)] ${
          compact ? "h-10 w-10 justify-center" : "w-full px-3 py-2"
        }`}
        aria-expanded={open}
        aria-haspopup="menu"
        aria-controls={menuId}
        aria-label={t("profile")}
        onClick={() => setOpen((v) => !v)}
      >
        <span
          className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[var(--navy)] text-xs font-semibold text-white"
          aria-hidden
        >
          {initials}
        </span>
        {!compact && (
          <span className="min-w-0 flex-1 truncate text-left text-sm font-semibold">
            {user.name || t("profile")}
          </span>
        )}
      </button>

      {open && (
        <div
          id={menuId}
          role="menu"
          className={`absolute z-50 mt-2 min-w-[10.5rem] overflow-hidden rounded-xl border border-[var(--line)] bg-white py-1 shadow-[var(--shadow)] ${
            compact ? "right-0" : "left-0 right-0"
          }`}
        >
          <Link
            href="/profile"
            role="menuitem"
            className="block px-3 py-2.5 text-sm font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
            onClick={() => {
              setOpen(false);
              onNavigate?.();
            }}
          >
            {t("profile")}
          </Link>
          <button
            type="button"
            role="menuitem"
            className="block w-full px-3 py-2.5 text-left text-sm font-medium text-[var(--navy)] hover:bg-[var(--bg)]"
            onClick={() => {
              setOpen(false);
              onNavigate?.();
              logout();
              router.push("/");
            }}
          >
            {t("logout")}
          </button>
        </div>
      )}
    </div>
  );
}
