import type { Metadata } from "next";
import { Noto_Sans_SC } from "next/font/google";
import { FeatureRequestDock } from "@/components/FeatureRequestDock";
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
  title: "Jiecai 杰财 — 中文协助报警",
  description: "帮助在美华人用中文描述情况，由志愿者回电协助正式报警。",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="zh-CN" className={`${sans.variable} ${display.variable} h-full`}>
      <body className="min-h-full antialiased">
        <I18nProvider>
          <AuthProvider>
            {children}
            <FeatureRequestDock />
          </AuthProvider>
        </I18nProvider>
      </body>
    </html>
  );
}
