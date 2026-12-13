import type { Metadata } from "next";
import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = {
  title: "纪念梁杰财",
  description: "纪念梁杰财（Jacky Jie Cai Liang），以及杰财网互助平台的由来。",
};

export default function MemorialPage() {
  return (
    <main className="flex min-h-screen flex-col">
      <SiteHeader />
      <article className="shell max-w-3xl flex-1 space-y-8 pb-16 pt-8">
        <div className="rise space-y-3">
          <Link href="/" className="text-sm text-[var(--muted)]">
            ← 返回
          </Link>
          <h1 className="brand text-4xl sm:text-5xl">纪念梁杰财</h1>
          <p className="text-lg text-[var(--muted)]">Jacky Jie Cai Liang</p>
        </div>

        <div className="panel rise rise-delay space-y-6 p-6 leading-8 text-[var(--ink)] sm:p-8">
          <p>
            梁杰财（Jacky Liang），来自广东恩平，2022 年来到纽约，在布鲁克林粤菜馆做厨师。他每天长时间站在炉灶前，把挣来的钱寄回家，照顾妻子、儿子和年迈的母亲。
          </p>
          <p>
            同事们记得他勤快、靠谱、心地善良：忙里偷闲会给大家包粽子，也常互相照顾。业余时间他在学英语，希望把日子过得更稳。
          </p>
          <p>
            2026 年 11 月 25 日晚，感恩节前夕，他结束约十一小时的工作后乘坐地铁回家。途中在布鲁克林 Fort Hamilton Parkway 站附近遭遇袭击，头部受重伤。2026 年 12 月 4 日，他在医院不治离世，终年 42 岁。事发前，他已买好机票，准备回中国看望家人。
          </p>
          <p>
            杰财平台以他的名字为念：希望在美国、尤其是语言不便的时候，人们也能被听懂、被协助，及时完成正式报警与求助。
          </p>
          <p className="text-sm text-[var(--muted)]">
            以上内容依据公开报道整理，谨以致敬。
          </p>
        </div>
      </article>
      <SiteFooter />
    </main>
  );
}
