import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "请求帮助",
  description: "用中文描述情况并留下电话，志愿者将回电协助正式报警。",
};

export default function HelpLayout({ children }: LayoutProps<"/help">) {
  return children;
}
