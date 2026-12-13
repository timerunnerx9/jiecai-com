"use client";

import { FormEvent, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { SiteHeader } from "@/components/SiteHeader";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";

export default function VolunteerPage() {
  const router = useRouter();
  const { user, token, loading, refresh } = useAuth();
  const [fullName, setFullName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [city, setCity] = useState("");
  const [languages, setLanguages] = useState("中文, English");
  const [bio, setBio] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/");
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
    setSubmitting(true);
    try {
      await api.volunteerSignup(token, {
        fullName: fullName.trim(),
        phone: phone.trim(),
        email: email.trim() || undefined,
        city: city.trim() || undefined,
        languages: languages.trim() || undefined,
        bio: bio.trim() || undefined,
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
      <section className="shell max-w-2xl space-y-6 pb-20 pt-4">
        <div className="rise space-y-2">
          <Link href="/" className="text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-4xl">志愿者注册</h1>
          <p className="text-[var(--muted)]">
            完成后即可查看求助列表，回电核实并协助报警。
          </p>
        </div>

        <form className="panel rise rise-delay space-y-4 p-6 sm:p-8" onSubmit={onSubmit}>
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
          <label className="block space-y-2 text-sm">
            <span>所在城市</span>
            <input
              className="field"
              value={city}
              onChange={(e) => setCity(e.target.value)}
              placeholder="例如 Los Angeles"
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>语言能力</span>
            <input
              className="field"
              value={languages}
              onChange={(e) => setLanguages(e.target.value)}
            />
          </label>
          <label className="block space-y-2 text-sm">
            <span>简介</span>
            <textarea
              className="field min-h-28 resize-y"
              value={bio}
              onChange={(e) => setBio(e.target.value)}
              placeholder="可简单介绍可协助的时段或经验"
            />
          </label>

          {error && <p className="text-sm text-[var(--danger)]">{error}</p>}

          <button type="submit" className="btn-primary" disabled={submitting}>
            {submitting ? "提交中…" : "成为志愿者"}
          </button>
        </form>
      </section>
    </main>
  );
}
