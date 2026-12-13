const API_BASE = process.env.NEXT_PUBLIC_API_BASE ?? "http://localhost:8080/api";

export type WeChatStatus = {
  enabled: boolean;
  mode: "demo" | "oauth";
};

export function wechatLoginStartURL(next = "/") {
  const path = next.startsWith("/") ? next : "/";
  return `${API_BASE}/auth/wechat/start?next=${encodeURIComponent(path)}`;
}

export function demoWeChatOpenId(name: string) {
  const key = name.trim().toLowerCase().replace(/\s+/g, "-") || "user";
  return `wx-demo-${encodeURIComponent(key)}`;
}

export async function fetchWeChatStatus(): Promise<WeChatStatus> {
  try {
    const res = await fetch(`${API_BASE}/auth/wechat/status`, { cache: "no-store" });
    if (!res.ok) {
      return { enabled: true, mode: "demo" };
    }
    const data = (await res.json()) as { enabled?: boolean; mode?: string };
    return {
      enabled: data.enabled !== false,
      mode: data.mode === "oauth" ? "oauth" : "demo",
    };
  } catch {
    return { enabled: true, mode: "demo" };
  }
}
