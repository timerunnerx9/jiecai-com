import type { Metadata } from "next";
import { Noto_Sans_SC } from "next/font/google";
import { FeatureRequestDock } from "@/components/FeatureRequestDock";
import { TestModeBanner } from "@/components/TestModeBanner";
import { TestModeTitle } from "@/components/TestModeTitle";
import { AuthProvider } from "@/lib/auth";
import { I18nProvider } from "@/lib/i18n";
import "./globals.css";

const sans = Noto_Sans_SC({
  variable: "--font-body",
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
});

const display = Noto_Sans_SC({
  variable: "--font-display",
  subsets: ["latin"],
  weight: ["700"],
});

export const metadata: Metadata = {
  metadataBase: new URL(
    (process.env.NEXT_PUBLIC_SITE_URL?.trim() || "https://jiecai-com.vercel.app").replace(/\/+$/, ""),
  ),
  title: {
    default: "【仅供测试】Jiecai 杰财 — 中文协助报警",
    template: "【仅供测试】%s | Jiecai 杰财",
  },
  description:
    "本平台旨在帮助在美华人用中文说明遭遇，由志愿者协助报警和求助。报案由你本人提交或签字。",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="zh-CN" className={`${sans.variable} ${display.variable} h-full`}>
      <body className="min-h-full antialiased">
        <I18nProvider>
          <AuthProvider>
            <TestModeBanner />
            <TestModeTitle />
            {children}
            <FeatureRequestDock />
          </AuthProvider>
        </I18nProvider>
      </body>
    </html>
  );
}
