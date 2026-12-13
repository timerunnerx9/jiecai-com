import type { MetadataRoute } from "next";

function siteOrigin(): string {
  const raw = process.env.NEXT_PUBLIC_SITE_URL?.trim() || "https://jiecai-com.vercel.app";
  return raw.replace(/\/+$/, "");
}

export default function sitemap(): MetadataRoute.Sitemap {
  const origin = siteOrigin();
  const paths = [
    "/",
    "/about",
    "/faq",
    "/help",
    "/login",
    "/memorial",
    "/privacy",
    "/terms",
    "/volunteer",
    "/volunteers",
  ];
  const now = new Date();
  return paths.map((path) => ({
    url: `${origin}${path === "/" ? "" : path}`,
    lastModified: now,
    changeFrequency: path === "/" || path === "/help" ? "weekly" : "monthly",
    priority: path === "/" ? 1 : path === "/help" || path === "/volunteer" ? 0.8 : 0.6,
  }));
}
