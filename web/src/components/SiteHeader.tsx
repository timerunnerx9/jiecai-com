"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";

export function SiteHeader() {
  const router = useRouter();
  const { user, logout } = useAuth();

  return (
    <header className="shell flex items-center justify-between py-6">
      <Link href="/" className="brand text-2xl tracking-wide">
        Jiecai <span className="text-[var(--accent)]">杰财</span>
      </Link>
      <div className="flex items-center gap-3 text-sm text-[var(--muted)]">
        {user ? (
          <>
            <span>{user.name}</span>
            <button
              type="button"
              className="btn-ghost px-3 py-2"
              onClick={() => {
                logout();
                router.push("/");
              }}
            >
              退出
            </button>
          </>
        ) : (
          <span>纪念梁杰财 · Jacky Liang</span>
        )}
      </div>
    </header>
  );
}
