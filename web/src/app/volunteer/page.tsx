"use client";

import { FormEvent, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { SiteHeader } from "@/components/SiteHeader";
import { VolunteerLanguagesFields } from "@/components/VolunteerLanguagesFields";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useI18n } from "@/lib/i18n";
import { US_STATES } from "@/lib/us-states";
import { DIALECT_OTHER_MAX } from "@/lib/volunteer-languages";

export default function VolunteerPage() {
  const router = useRouter();
  const { t } = useI18n();
  const { user, token, loading, refresh } = useAuth();
  const [fullName, setFullName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [state, setState] = useState("");
  const [city, setCity] = useState("");
  const [volunteerLanguages, setVolunteerLanguages] = useState<string[]>(["zh", "en"]);
  const [volunteerDialects, setVolunteerDialects] = useState<string[]>(["mandarin"]);
  const [dialectOther, setDialectOther] = useState("");
  const [bio, setBio] = useState("");
  const [agreed, setAgreed] = useState(false);
  const [confidentiality, setConfidentiality] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/login?next=/volunteer");
    }
  }, [loading, user, router]);

  useEffect(() => {
    if (user?.isVolunteer) {
      router.replace("/volunteer/dashboard");
    }
  }, [user, router]);

  useEffect(() => {
    if (user?.name) setFullName(user.name);
    if (user?.phone) setPhone(user.phone);
    if (user?.email) setEmail(user.email);
  }, [user]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!token) return;
    setError("");
    if (!agreed) {
      setError("请先阅读并同意志愿者职责与限制");
      return;
    }
    if (!confidentiality) {
      setError(t("confidentialityAccept"));
      return;
    }
    if (!state) {
      setError("请选择可协助的州 / 地区");
      return;
    }
    if (volunteerLanguages.length === 0) {
      setError(t("volLangRequired"));
      return;
    }
    if (volunteerLanguages.includes("zh") && volunteerDialects.length === 0) {
      setError(t("volDialectRequired"));
      return;
    }
    if (volunteerDialects.includes("other") && !dialectOther.trim()) {
      setError(t("volDialectOtherRequired"));
      return;
    }
    if (dialectOther.trim().length > DIALECT_OTHER_MAX) {
      setError(t("volDialectOtherRequired"));
      return;
    }
    setSubmitting(true);
    try {
      await api.volunteerSignup(token, {
        fullName: fullName.trim(),
        phone: phone.trim(),
        email: email.trim() || undefined,
        state,
        city: city.trim() || undefined,
        volunteerLanguages,
        volunteerDialects: volunteerLanguages.includes("zh") ? volunteerDialects : [],
        dialectOther: volunteerDialects.includes("other") ? dialectOther.trim() : "",
        bio: bio.trim() || undefined,
        acceptConfidentiality: true,
      });
      await refresh();
      router.push("/volunteer/dashboard");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "注册失败");
    } finally {
      setSubmitting(false);
    }
  }

  if (loading || !user) {
    return (
      <main>
        <SiteHeader />
        <p className="shell py-20 text-[var(--muted)]">加载中…</p>
      </main>
    );
  }

  return (
    <main>
      <SiteHeader />
      <section className="shell max-w-2xl space-y-5 pb-10 pt-3 sm:space-y-6 sm:pb-20 sm:pt-4">
        <div className="rise space-y-2">
          <Link href="/" className="inline-flex min-h-10 items-center text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-3xl sm:text-4xl">志愿者注册</h1>
          <p className="text-sm text-[var(--muted)] sm:text-base">
            请选择你主要协助的州与语言，方便按地区和语言匹配求助。提交后需管理员审核通过，方可查看求助信息。
          </p>
        </div>

        <form className="panel rise rise-delay space-y-4 p-4 sm:p-6 md:p-8" onSubmit={onSubmit}>
          <label className="block space-y-2 text-sm">
            <span>姓名 *</span>
            <input
              className="field"
              required
              value={fullName}
              onChange={(e) => setFullName(e.target.value)}
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>电话 *</span>
            <input
              className="field"
              required
              inputMode="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>邮箱</span>
            <input
              className="field"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </label>
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="block space-y-2 text-sm">
              <span>协助地区（州）*</span>
              <select
                className="field"
                required
                value={state}
                onChange={(e) => setState(e.target.value)}
              >
                <option value="">请选择州</option>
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
                placeholder="例如 Los Angeles"
              />
            </label>
          </div>

          <VolunteerLanguagesFields
            languages={volunteerLanguages}
            dialects={volunteerDialects}
            dialectOther={dialectOther}
            onLanguagesChange={setVolunteerLanguages}
            onDialectsChange={setVolunteerDialects}
            onDialectOtherChange={setDialectOther}
            disabled={submitting}
          />

          <label className="block space-y-2 text-sm">
            <span>简介</span>
            <textarea
              className="field min-h-28 resize-y"
              value={bio}
              onChange={(e) => setBio(e.target.value)}
              placeholder="可简单介绍可协助的时段或经验"
            />
          </label>

          <label className="flex items-start gap-3 text-sm leading-6 text-[var(--navy)]">
            <input
              type="checkbox"
              className="mt-1 h-4 w-4 shrink-0 accent-[var(--accent)]"
              checked={agreed}
              onChange={(e) => setAgreed(e.target.checked)}
              required
            />
            <span>
              我已阅读并同意
              <Link href="/volunteers" className="mx-1 font-semibold text-[var(--accent)] underline-offset-2 hover:underline">
                志愿者职责与限制
              </Link>
            </span>
          </label>

          <label className="flex items-start gap-3 text-sm leading-6 text-[var(--navy)]">
            <input
              type="checkbox"
              className="mt-1 h-4 w-4 shrink-0 accent-[var(--accent)]"
              checked={confidentiality}
              onChange={(e) => setConfidentiality(e.target.checked)}
              required
            />
            <span>
              <span className="font-semibold">{t("confidentialityTitle")}：</span>
              {t("confidentialityItems")}
            </span>
          </label>

          {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

          <button
            type="submit"
            className="btn-primary w-full sm:w-auto"
            disabled={submitting || !agreed || !confidentiality}
          >
            {submitting ? "提交中…" : "成为志愿者"}
          </button>
        </form>
      </section>
    </main>
  );
}
