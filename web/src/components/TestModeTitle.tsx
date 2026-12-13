"use client";

import { useEffect } from "react";
import { usePathname } from "next/navigation";
import { useI18n } from "@/lib/i18n";

const ZH_PREFIX = "【仅供测试】";
const EN_PREFIX = "[TEST]";

function stripTestPrefix(title: string): string {
  let next = title;
  if (next.startsWith(ZH_PREFIX)) next = next.slice(ZH_PREFIX.length);
  if (next.startsWith(`${EN_PREFIX} `)) next = next.slice(EN_PREFIX.length + 1);
  else if (next.startsWith(EN_PREFIX)) next = next.slice(EN_PREFIX.length).trimStart();
  return next;
}

/** Keeps <title> prefixed for the active locale after client navigations. */
export function TestModeTitle() {
  const { locale } = useI18n();
  const pathname = usePathname();

  useEffect(() => {
    const apply = () => {
      const bare = stripTestPrefix(document.title);
      document.title =
        locale === "en" ? `${EN_PREFIX} ${bare}` : `${ZH_PREFIX}${bare}`;
    };

    apply();
    // Next may set title after paint on route change.
    const id = window.setTimeout(apply, 0);
    return () => window.clearTimeout(id);
  }, [locale, pathname]);

  return null;
}
