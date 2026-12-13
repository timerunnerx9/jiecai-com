import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "志愿者招募",
  description:
    "杰财网志愿者职责与限制：回电、倾听、翻译、整理材料，陪同受害人本人报案。不提供法律意见，不代替报案。",
};

export default function VolunteersLayout({ children }: LayoutProps<"/volunteers">) {
  return children;
}
