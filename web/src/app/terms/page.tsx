import type { Metadata } from "next";
import { LegalDocument } from "@/components/LegalDocument";

export const metadata: Metadata = {
  title: "服务条款",
  description: "杰财网服务条款：志愿者协助说明、纽约州适用、免责与使用约定。",
};

export default function TermsPage() {
  return <LegalDocument kind="terms" />;
}
