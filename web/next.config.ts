import type { NextConfig } from "next";

// JIECAI_API_ORIGIN is the Go API. A trailing slash would produce
// `https://host//api/...` in the rewrite, so it is stripped. On Vercel this
// is read at build time: set the variable, then redeploy.
function apiOrigin(): string {
  const raw = process.env.JIECAI_API_ORIGIN?.trim() || "http://localhost:8080";
  return raw.replace(/\/+$/, "");
}

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  async headers() {
    // Allow in-page mic for Web Speech / keyboard dictation; do not block microphone.
    return [
      {
        source: "/:path*",
        headers: [
          {
            key: "Permissions-Policy",
            value: "microphone=(self)",
          },
        ],
      },
    ];
  },
  async rewrites() {
    const origin = apiOrigin();
    return [
      {
        source: "/api/:path*",
        destination: `${origin}/api/:path*`,
      },
    ];
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
