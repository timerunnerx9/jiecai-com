import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "志愿者",
  description: "成为杰财网志愿者，协助求助者用中文对接正规报警流程。",
};

export default function VolunteerLayout({ children }: LayoutProps<"/volunteer">) {
  return children;
}
