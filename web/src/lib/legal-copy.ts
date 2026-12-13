export type LegalSection = { heading: string; body: string[] };
type Locale = "zh" | "en";

const privacy: Record<Locale, LegalSection[]> = {
  zh: [
    {
      heading: "我们收集的信息",
      body: [
        "求助请求：事件描述、电话（必填）、可选的姓名、邮箱、城市与州，以及你勾选的同意项与提交人身份（受害人本人或已获授权）。",
        "账号信息（如你注册）：姓名、邮箱或电话、密码哈希、界面语言。",
        "志愿者资料（如你申请）：姓名、电话、可选邮箱、可协助地区、语言/方言、简介，以及保密协议同意时间。",
        "协作记录：志愿者备注、参与记录、进度变更（含报案确认说明与可选报案编号）。",
        "访问日志：已加入的志愿者或管理员查看完整联系方式时会留下查看记录。",
      ],
    },
    {
      heading: "谁可以看见这些信息",
      body: [
        "完整电话、邮箱与事件陈述仅对已加入该请求的、经审核通过的志愿者以及管理员可见。",
        "公开的志愿者工作台列表只显示脱敏联系方式（例如电话后四位、遮挡后的邮箱）和简短摘要。",
        "未经审核或未加入该请求的志愿者不能看到完整个人信息。",
      ],
    },
    {
      heading: "向警方或其他机构披露",
      body: [
        "我们不会在未经请求人知情同意的情况下，把你的个人信息提供给警方或其他机构。志愿者可在你同意后协助你本人向纽约市警察局（NYPD）或纽约州其他执法机关报案。",
      ],
    },
    {
      heading: "处理与托管服务",
      body: [
        "本站前端托管于 Vercel，API 托管于 Render，数据库使用 Neon Postgres。",
        "若你使用浏览器语音输入，音频可能由浏览器厂商的语音识别服务处理。我们不把该音频另行存储到本站服务器。",
      ],
    },
    {
      heading: "保存期限",
      body: [
        "求助记录在案件结案后继续保存 12 个月，除非你更早提出删除。结案后届满或你提出删除时，我们将删除或去标识化相关个人信息，法律要求保留的除外。",
      ],
    },
    {
      heading: "删除与撤回同意",
      body: [
        "你可通过本站联系邮箱申请删除数据或撤回同意。我们将在合理期限内处理，法律要求继续保存的除外。联系邮箱由环境变量配置，显示在页脚「联系我们」。",
      ],
    },
    {
      heading: "安全与纽约 SHIELD 法案",
      body: [
        "我们采取合理的行政、技术和物理措施保护个人信息，包括访问控制、传输加密和最小必要原则。无法保证绝对安全。",
        "如发生纽约州《SHIELD 法案》所定义的安全事件，我们将依法通知受影响的纽约居民。",
      ],
    },
    {
      heading: "我们不出售数据",
      body: ["我们不会出售你的个人信息。"],
    },
    {
      heading: "年满 18 岁",
      body: ["本服务仅向 18 岁以上的人士提供。提交求助即表示你确认已年满 18 岁。"],
    },
  ],
  en: [
    {
      heading: "Information we collect",
      body: [
        "Help requests: incident description, phone (required), optional name, email, city and state, plus the consent checkboxes you accept and whether you are the victim or an authorized person.",
        "Account information (if you register): name, email or phone, password hash, interface language.",
        "Volunteer profile (if you apply): name, phone, optional email, area you can assist, languages/dialects, bio, and confidentiality-agreement timestamp.",
        "Collaboration records: volunteer notes, participants, stage changes (including filing confirmation notes and an optional report number).",
        "Access logs: a record when a joined volunteer or an admin views full contact details.",
      ],
    },
    {
      heading: "Who can see this information",
      body: [
        "Full phone, email, and story are visible only to approved volunteers who have joined that request, and to admins.",
        "The open volunteer list shows masked contact (for example last four digits of the phone and a redacted email) and a short summary only.",
        "Volunteers who are not approved, or who have not joined the request, cannot see full personal information.",
      ],
    },
    {
      heading: "Disclosure to police or other agencies",
      body: [
        "We do not disclose your personal information to police or other agencies without the requester’s informed consent. Volunteers may, with your consent, help you report to the NYPD or other New York law-enforcement agencies yourself.",
      ],
    },
    {
      heading: "Processors and hosting",
      body: [
        "The site frontend is hosted on Vercel, the API on Render, and the database on Neon Postgres.",
        "If you use in-browser speech input, audio may be sent to the browser vendor’s speech-recognition service. We do not separately store that audio on our servers.",
      ],
    },
    {
      heading: "Retention",
      body: [
        "Help-request records are kept until the case is closed plus 12 months, unless you request deletion sooner. After that, or upon a deletion request, we delete or de-identify personal information except where the law requires us to keep it.",
      ],
    },
    {
      heading: "Deletion and withdrawal of consent",
      body: [
        "You may request deletion or withdraw consent through the contact email on this site. We will handle requests within a reasonable time except where the law requires us to retain information. The contact address is configured by environment variable and appears in the footer as Contact.",
      ],
    },
    {
      heading: "Security and the New York SHIELD Act",
      body: [
        "We use reasonable administrative, technical, and physical safeguards, including access controls, encryption in transit, and data minimization. No system is perfectly secure.",
        "If a security event occurs as defined by New York’s SHIELD Act, we will notify affected New York residents as required by law.",
      ],
    },
    {
      heading: "We do not sell data",
      body: ["We do not sell your personal information."],
    },
    {
      heading: "18 years or older",
      body: ["This service is for people 18 or older. Submitting a request confirms you are 18+."],
    },
  ],
};

const terms: Record<Locale, LegalSection[]> = {
  zh: [
    {
      heading: "服务性质",
      body: [
        "杰财网是面向纽约市与纽约州受害人的志愿者互助平台（当前为封闭内测）。志愿者协助用中文整理情况、翻译材料，并陪同你向警方或其他机构报案。",
        "本站不是执法机关，也不是律师事务所。志愿者不提供法律意见或移民意见，也不代表警方或任何政府机构。",
      ],
    },
    {
      heading: "报案由你本人完成",
      body: [
        "我们不会代替你报案。报案由你本人提交或签字。志愿者可以协助准备材料、翻译并陪你完成报警。向 NYPD 报案时，你可以要求免费中文口译。",
      ],
    },
    {
      heading: "不保证结果",
      body: [
        "我们不保证警方一定受理、立案或采取任何行动，也不保证任何特定结果。",
      ],
    },
    {
      heading: "紧急情况",
      body: ["生命或人身安全受到威胁时，请立即拨打 911。不要等待本站回电。"],
    },
    {
      heading: "志愿者行为规范",
      body: [
        "志愿者须对案件信息保密，只通过本平台沟通；不得冒充警察或律师；不得提供法律或移民意见；不得收受钱款或礼物；不得承诺结果；不得代替受害人签名；通话前须告知身份并征得同意。",
      ],
    },
    {
      heading: "如实陈述",
      body: [
        "请如实描述情况。故意向警方作虚假报案在纽约州可能构成违法。我们可能拒绝协助恶意或虚假请求。",
      ],
    },
    {
      heading: "适用法律",
      body: ["本条款受纽约州法律管辖，冲突法规则除外。"],
    },
    {
      heading: "责任限制",
      body: [
        "在法律允许的范围内，本站、管理员与志愿者不对间接、附带、特殊或后果性损害负责，也不对警方是否受理或案件结果负责。本平台按「现状」提供。",
      ],
    },
  ],
  en: [
    {
      heading: "Nature of the service",
      body: [
        "Jiecai is a volunteer mutual-aid platform for victims in New York City and New York State (currently a closed beta). Volunteers help describe the situation in Chinese, translate materials, and accompany you when you report to police or other agencies.",
        "This site is not a law-enforcement agency or a law firm. Volunteers do not give legal or immigration advice and do not represent the police or any government agency.",
      ],
    },
    {
      heading: "You file the report yourself",
      body: [
        "We will not file a report for you. You submit or sign the report yourself. Volunteers may help prepare materials, translate, and accompany you. When reporting to the NYPD, you can request a free Chinese interpreter.",
      ],
    },
    {
      heading: "No guarantee of outcome",
      body: [
        "We do not guarantee that police will accept a report, open a case, take any action, or that any particular outcome will occur.",
      ],
    },
    {
      heading: "Emergencies",
      body: ["If you or someone else is in danger, call 911 immediately. Do not wait for a callback from this site."],
    },
    {
      heading: "Volunteer conduct",
      body: [
        "Volunteers must keep case information confidential and communicate only through this platform; must not impersonate police or lawyers; must not give legal or immigration advice; must not accept money or gifts; must not promise results; must not sign for the victim; and must identify themselves and obtain consent before any call.",
      ],
    },
    {
      heading: "Truthful statements",
      body: [
        "Describe the situation truthfully. Knowingly making a false report to police can be a crime in New York. We may refuse to assist abusive or false requests.",
      ],
    },
    {
      heading: "Governing law",
      body: ["These terms are governed by the laws of the State of New York, without regard to conflict-of-law rules."],
    },
    {
      heading: "Limitation of liability",
      body: [
        "To the extent permitted by law, the site, admins, and volunteers are not liable for indirect, incidental, special, or consequential damages, or for whether police accept a report or for any case outcome. The platform is provided “as is.”",
      ],
    },
  ],
};

export function legalSections(kind: "privacy" | "terms", locale: Locale): LegalSection[] {
  return kind === "privacy" ? privacy[locale] : terms[locale];
}
