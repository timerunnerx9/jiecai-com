import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "常见问题",
  description: "杰财网常见问题：求助是否需注册、志愿者做什么、是否能替你报案。",
};

export default function FaqLayout({ children }: { children: React.ReactNode }) {
  return children;
}
