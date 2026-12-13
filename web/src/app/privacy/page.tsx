import type { Metadata } from "next";
import { LegalDocument } from "@/components/LegalDocument";

export const metadata: Metadata = {
  title: "安全与隐私",
  description: "杰财网如何收集与使用求助所需信息：仅已加入的审核志愿者与管理员可见完整联系方式。",
};

export default function PrivacyPage() {
  return <LegalDocument kind="privacy" />;
}
