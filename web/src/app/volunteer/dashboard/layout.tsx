import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "志愿者工作台",
  description: "查看与跟进求助请求、更新状态、添加备注。",
  robots: { index: false, follow: false },
};

export default function VolunteerDashboardLayout({
  children,
}: LayoutProps<"/volunteer/dashboard">) {
  return children;
}
