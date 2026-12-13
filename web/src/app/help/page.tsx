"use client";

import { FormEvent, useState } from "react";
import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { VoiceDictation } from "@/components/VoiceDictation";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";
import { US_STATES } from "@/lib/us-states";

const STORY_SAMPLE = `例如：昨天晚上约 9 点，在纽约地铁 D 线 Fort Hamilton Parkway 站附近，我下班回家时与 2–3 人发生冲突，头部受伤已就医。希望志愿者回电，协助整理英文报案说明。`;

export default function HelpPage() {
  const { t } = useI18n();
  const { token } = useAuth();
  const [story, setStory] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [contactName, setContactName] = useState("");
  const [state, setState] = useState("");
  const [city, setCity] = useState("");
  const [error, setError] = useState("");
  const [doneId, setDoneId] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");

    if (!story.trim()) {
      setError("请尽量描述时间、地点、人物、事件");
      return;
    }
    if (!phone.trim()) {
      setError("请留下电话，方便回电");
      return;
    }

    setSubmitting(true);
    try {
      const req = await api.createHelp(
        {
          story: story.trim(),
          phone: phone.trim(),
          email: email.trim() || undefined,
          contactName: contactName.trim() || undefined,
          state: state || undefined,
          city: city.trim() || undefined,
        },
        token,
      );
      setDoneId(req.shortId || req.id);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "提交失败");
    } finally {
      setSubmitting(false);
    }
  }

  if (doneId) {
    return (
      <main className="flex min-h-screen flex-col">
        <SiteHeader />
        <section className="shell max-w-2xl flex-1 space-y-6 py-10 sm:py-16">
          <div className="panel rise p-5 sm:p-8">
            <p className="brand text-3xl text-[var(--ok)] sm:text-4xl">已收到</p>
            <p className="mt-4 text-sm leading-7 text-[var(--muted)] sm:text-base">
              志愿者会尽快回电核实情况，并协助您准备正式报警材料。请保持电话畅通。
            </p>
            <p className="mt-3 text-sm text-[var(--muted)]">请求编号：{doneId}</p>
            <p className="mt-4 text-sm leading-6 text-[var(--muted)]">{t("disclaimer")}</p>
            <div className="mt-8 flex flex-col gap-3 sm:flex-row">
              {token && (
                <Link href="/help/mine" className="btn-primary inline-flex w-full sm:w-auto">
                  查看我的求助
                </Link>
              )}
              <Link href="/" className="btn-secondary inline-flex w-full sm:w-auto">
                返回首页
              </Link>
            </div>
          </div>
        </section>
        <SiteFooter />
      </main>
    );
  }

  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <section className="shell max-w-2xl flex-1 space-y-5 pb-10 pt-3 sm:space-y-6 sm:pb-16 sm:pt-4">
        <div className="rise space-y-2 sm:space-y-3">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-3xl leading-tight sm:text-4xl">请尽量清楚地描述事件</h1>
          <p className="text-sm leading-6 text-[var(--muted)] sm:text-base">
            尽量描述时间、地点、人物、事件。无需注册，电话必填以便回电。
          </p>
        </div>

        <form className="panel rise rise-delay space-y-5 p-4 sm:p-6 md:p-8" onSubmit={onSubmit}>
          <div className="space-y-2 text-sm">
            <VoiceDictation value={story} onChange={setStory} placeholder={STORY_SAMPLE} />
          </div>

          <div className="border-t border-[var(--line)] pt-5">
            <p className="mb-4 text-sm font-medium">事件地区（方便匹配志愿者）</p>
            <div className="mb-5 grid gap-4 sm:grid-cols-2">
              <label className="block space-y-2 text-sm">
                <span>州（可选）</span>
                <select className="field" value={state} onChange={(e) => setState(e.target.value)}>
                  <option value="">未选择</option>
                  {US_STATES.map((s) => (
                    <option key={s.code} value={s.code}>
                      {s.zh} · {s.name} ({s.code})
                    </option>
                  ))}
                </select>
              </label>
              <label className="block space-y-2 text-sm">
                <span>城市（可选）</span>
                <input
                  className="field"
                  value={city}
                  onChange={(e) => setCity(e.target.value)}
                  placeholder="例如 Brooklyn"
                />
              </label>
            </div>

            <p className="mb-4 text-sm font-medium">联系方式</p>
            <div className="space-y-4">
              <label className="block space-y-2 text-sm">
                <span>
                  电话号码 <span className="text-[var(--danger)]">*</span>
                </span>
                <input
                  className="field"
                  required
                  inputMode="tel"
                  autoComplete="tel"
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  placeholder="+1 ..."
                />
              </label>

              <label className="block space-y-2 text-sm">
                <span>姓名（可选）</span>
                <input
                  className="field"
                  autoComplete="name"
                  value={contactName}
                  onChange={(e) => setContactName(e.target.value)}
                  placeholder="方便称呼"
                />
              </label>

              <label className="block space-y-2 text-sm">
                <span>邮箱（可选）</span>
                <input
                  className="field"
                  type="email"
                  autoComplete="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="可选"
                />
              </label>
            </div>
          </div>

          <div className="rounded-xl border border-[var(--line)] bg-[var(--bg)] px-4 py-3 text-sm leading-6 text-[var(--muted)]">
            {t("disclaimer")}
          </div>

          {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

          <button type="submit" className="btn-primary w-full sm:w-auto" disabled={submitting}>
            {submitting ? "提交中…" : "提交求助"}
          </button>
        </form>
      </section>
      <SiteFooter />
    </main>
  );
}
