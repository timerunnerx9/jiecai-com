import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "登录",
  description: "登录杰财网，加入志愿者或管理你的协助请求。",
};

export default function LoginLayout({ children }: LayoutProps<"/login">) {
  return children;
}
