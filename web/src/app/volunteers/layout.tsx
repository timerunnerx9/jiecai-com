import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "志愿者招募",
  description: "了解杰财网志愿者要求与流程，申请加入并协助求助者正式报警。",
};

export default function VolunteersLayout({ children }: LayoutProps<"/volunteers">) {
  return children;
}
